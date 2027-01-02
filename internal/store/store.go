// Package store keeps what students did, under a random ID. It uses a SQLite
// file on a laptop and Postgres when live. Times are kept as days, because
// nobody needs to know the hour someone studied.
package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"learningcapsules/internal/learn"

	"github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

type Store struct {
	db *sql.DB
	pg bool
}

const schema = `
CREATE TABLE IF NOT EXISTS students (id TEXT PRIMARY KEY, joined TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS events (
  student TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
  course TEXT NOT NULL, n INTEGER NOT NULL, day TEXT NOT NULL, data TEXT NOT NULL,
  PRIMARY KEY (student, course, n)
);
CREATE TABLE IF NOT EXISTS counts (day TEXT NOT NULL, event TEXT NOT NULL, n INTEGER NOT NULL, PRIMARY KEY (day, event));
`

// ErrTaken means this step was already saved, usually by a second tap.
var ErrTaken = errors.New("already saved")

// Open opens or creates a SQLite file.
func Open(path string) (*Store, error) {
	// secure_delete overwrites removed rows, so "deleted" means deleted.
	db, err := sql.Open("sqlite3", "file:"+path+"?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=on&_secure_delete=on")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(schema)
	return &Store{db: db}, err
}

// lockID names the lock that lets only one copy create the tables.
const lockID = 7341902262

// OpenPostgres connects and creates the tables if needed. Its errors are safe
// to show on a page: they never hold the address, user or password.
func OpenPostgres(dsn string) (*Store, error) {
	// Neon can also show the address as a psql command. Accept that too.
	dsn = strings.Trim(strings.TrimSpace(strings.TrimPrefix(dsn, "psql")), `"'`)
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return nil, errors.New("DATABASE_URL must be an address that starts with postgresql://")
	}
	v := u.Query()
	v.Set("binary_parameters", "yes") // one round trip a query, so a transaction pooler is fine too
	v.Del("channel_binding")          // the driver doesn't know this setting
	u.RawQuery = v.Encode()
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		return nil, errors.New("can't use DATABASE_URL")
	}
	db.SetMaxOpenConns(10)
	db.SetConnMaxIdleTime(time.Minute)
	if err := migrate(db); err != nil {
		db.Close()
		slog.Error("database", "err", err)
		var pe *pq.Error
		if !errors.As(err, &pe) {
			return nil, errors.New("DATABASE_URL: can't reach the database. Check that the whole address was copied")
		}
		if pe.Code == "28P01" || pe.Code == "28000" {
			return nil, errors.New("DATABASE_URL: the database refused the user name or password. Copy the address again with the password shown, not hidden by stars")
		}
		return nil, errors.New("DATABASE_URL: the database answered with error " + string(pe.Code))
	}
	return &Store{db: db, pg: true}, nil
}

func migrate(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock($1)`, lockID); err != nil {
		return err
	}
	for _, s := range strings.Split(schema, ";") {
		if strings.TrimSpace(s) != "" {
			if _, err := tx.Exec(s); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// q numbers the placeholders for Postgres.
func (s *Store) q(text string) string {
	if !s.pg {
		return text
	}
	var b strings.Builder
	n := 0
	for _, r := range text {
		if r == '?' {
			n++
			b.WriteString("$" + strconv.Itoa(n))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Ping() error  { return s.db.Ping() }

// key is what we store in place of the code in a student's browser, so the
// database alone can't be used to open anyone's progress.
func key(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Students counts everyone.
func (s *Store) Students() (n int, err error) {
	err = s.db.QueryRow(`SELECT COUNT(*) FROM students`).Scan(&n)
	return
}

func (s *Store) Known(token string) (bool, error) {
	var n int
	err := s.db.QueryRow(s.q(`SELECT COUNT(*) FROM students WHERE id=?`), key(token)).Scan(&n)
	return n > 0, err
}

// Join saves a new student together with the first thing they did.
func (s *Store) Join(token, course, day string, e learn.Event) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(s.q(`INSERT INTO students VALUES (?,?)`), key(token), day); err != nil {
		return err
	}
	if err := s.add(tx, token, course, day, 0, e); err != nil {
		return err
	}
	return tx.Commit()
}

type execer interface {
	Exec(string, ...any) (sql.Result, error)
}

func (s *Store) add(x execer, token, course, day string, n int, e learn.Event) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	r, err := x.Exec(s.q(`INSERT INTO events (student,course,n,day,data) VALUES (?,?,?,?,?) ON CONFLICT DO NOTHING`), key(token), course, n, day, string(b))
	if err != nil {
		return err
	}
	if k, err := r.RowsAffected(); err != nil || k == 0 {
		return errors.Join(err, ErrTaken)
	}
	return nil
}

// Add saves step n. Two taps at once can't both count, because each step has
// one number.
func (s *Store) Add(token, course, day string, n int, e learn.Event) error {
	return s.add(s.db, token, course, day, n, e)
}

func (s *Store) Events(token, course string) ([]learn.Event, error) {
	rows, err := s.db.Query(s.q(`SELECT data FROM events WHERE student=? AND course=? ORDER BY n`), key(token), course)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []learn.Event
	for rows.Next() {
		var b string
		var e learn.Event
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(b), &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Delete removes everything about a student.
func (s *Store) Delete(token string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range []string{`DELETE FROM events WHERE student=?`, `DELETE FROM students WHERE id=?`} {
		if _, err := tx.Exec(s.q(t), key(token)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Count adds one to a total that isn't tied to anyone.
func (s *Store) Count(day, event string) {
	_, err := s.db.Exec(s.q(`INSERT INTO counts VALUES (?,?,1) ON CONFLICT (day,event) DO UPDATE SET n=counts.n+1`), day, event)
	if err != nil {
		slog.Error("count", "err", err)
	}
}

// Counts returns totals by day, newest first.
func (s *Store) Counts() (days []string, n map[string]map[string]int, err error) {
	rows, err := s.db.Query(`SELECT day,event,n FROM counts ORDER BY day DESC`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	n = map[string]map[string]int{}
	for rows.Next() {
		var d, e string
		var k int
		if err := rows.Scan(&d, &e, &k); err != nil {
			return nil, nil, err
		}
		if n[d] == nil {
			n[d] = map[string]int{}
			days = append(days, d)
		}
		n[d][e] = k
	}
	return days, n, rows.Err()
}

// Each calls f with every event in a course, and nothing about who did it.
func (s *Store) Each(course string, f func(learn.Event)) error {
	rows, err := s.db.Query(s.q(`SELECT data FROM events WHERE course=?`), course)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var b string
		var e learn.Event
		if err := rows.Scan(&b); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(b), &e); err != nil {
			return err
		}
		f(e)
	}
	return rows.Err()
}
