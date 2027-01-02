// Package app serves the pages.
package app

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"learningcapsules/internal/course"
	"learningcapsules/internal/learn"
	"learningcapsules/internal/store"
)

//go:embed static templates
var files embed.FS

type Options struct {
	Name, Operator, Support, AdminPass string
	// Invite opens capsules a teacher hasn't checked yet, to people whose link
	// ends in ?in=CODE. Without it, only checked capsules can be seen.
	Invite      string
	MaxStudents int
	Dev         bool
}

type App struct {
	Options
	St      *store.Store
	Now     func() time.Time
	all     []*course.Course
	checked []*course.Course // the same courses, with only what a teacher approved
}

func New(o Options, st *store.Store, courses []*course.Course) *App {
	a := &App{Options: o, St: st, Now: time.Now, all: courses}
	for _, c := range courses {
		a.checked = append(a.checked, c.Only(func(s *course.Subtopic) bool { return s.Reviewed }))
	}
	return a
}

// The day changes at midnight in the middle of the US, which is close enough
// for counting.
var central = func() *time.Location {
	l, err := time.LoadLocation("America/Chicago")
	if err != nil {
		panic(err)
	}
	return l
}()

func (a *App) today() string { return a.Now().In(central).Format(time.DateOnly) }

var pages = func() map[string]*template.Template {
	fm := template.FuncMap{
		"level":  course.LevelName,
		"levels": func() []int { return []int{0, 1, 2}[:course.TopLevel+1] },
		"add":    func(a, b int) int { return a + b },
		"date": func(d string) string {
			t, err := time.Parse(time.DateOnly, d)
			if err != nil {
				return d
			}
			return t.Format("January 2, 2006")
		},
	}
	m := map[string]*template.Template{}
	names, _ := fs.Glob(files, "templates/*.html")
	for _, n := range names {
		b := strings.TrimSuffix(filepath.Base(n), ".html")
		if b != "base" && b != "parts" {
			m[b] = template.Must(template.New("base.html").Funcs(fm).ParseFS(files, "templates/base.html", "templates/parts.html", n))
		}
	}
	return m
}()

// version changes whenever a static file does, so phones never mix old styling
// with a new page.
var version = func() string {
	h := sha256.New()
	fs.WalkDir(files, "static", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := files.ReadFile(p)
			h.Write(b)
		}
		return err
	})
	return hex.EncodeToString(h.Sum(nil))[:10]
}()

// view is what every page receives.
type view struct {
	A        *App
	V        string
	Title    string
	C        *course.Course
	S        *learn.State
	I        learn.Item
	Saved    bool // this browser has progress
	Note     string
	Picks    []int
	Right    int
	Passages []passage
	Data     any
}

func (a *App) render(w http.ResponseWriter, code int, page string, v view) {
	v.A, v.V = a, version
	var b bytes.Buffer
	if err := pages[page].Execute(&b, v); err != nil {
		slog.Error("render", "page", page, "err", err)
		http.Error(w, "Something went wrong on our side. Try again in a minute.", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	b.WriteTo(w)
}

func (a *App) message(w http.ResponseWriter, code int, title, note string) {
	a.render(w, code, "message", view{Title: title, Note: note})
}

func (a *App) fail(w http.ResponseWriter, err error) {
	slog.Error("request", "err", err)
	a.message(w, 500, "That didn’t work", "Something went wrong on our side, and your earlier progress is safe. Go back and try once more.")
}

func (a *App) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", a.front)
	m.HandleFunc("GET /c/{course}", a.in(a.home))
	m.HandleFunc("GET /c/{course}/learn", a.in(a.learn))
	m.HandleFunc("GET /c/{course}/quiz", a.in(a.quiz))
	m.HandleFunc("POST /c/{course}/quiz", a.in(a.mark))
	m.HandleFunc("POST /c/{course}/keep", a.in(a.keep))
	m.HandleFunc("GET /c/{course}/result", a.in(a.result))
	m.HandleFunc("POST /c/{course}/do", a.in(a.do))
	m.HandleFunc("GET /privacy", func(w http.ResponseWriter, r *http.Request) {
		_, ok, err := a.student(r)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.render(w, 200, "privacy", view{Title: "What we keep", Saved: ok})
	})
	m.HandleFunc("POST /delete", a.erase)
	m.HandleFunc("GET /admin", a.admin)
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := a.St.Ping(); err != nil {
			http.Error(w, "database", 503)
			return
		}
		w.Write([]byte("ok\n"))
	})
	m.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("User-agent: *\nDisallow: /admin\n"))
	})
	st, _ := fs.Sub(files, "static")
	serve := http.StripPrefix("/static/", http.FileServerFS(st))
	m.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		// A versioned address never changes its content, and neither does a font.
		// The style sheet and the page must ask for a font by the same address, or
		// it's downloaded twice.
		if r.URL.Query().Get("v") == version || strings.HasSuffix(r.URL.Path, ".woff2") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		serve.ServeHTTP(w, r)
	})
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		a.message(w, 404, "There’s nothing here", "The address may have a typo, or the page may have moved.")
	})
	return a.wrap(http.NewCrossOriginProtection().Handler(m))
}

func (a *App) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "no-referrer") // links can carry an invitation
		if !a.Dev {
			hd.Set("Strict-Transport-Security", "max-age=31536000")
		}
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			hd.Set("Cache-Control", "no-store")
			if code := r.URL.Query().Get("in"); code != "" && r.Method == "GET" {
				if a.Invite != "" && same(code, a.Invite) {
					a.cookie(w, "in", code)
				}
				http.Redirect(w, r, r.URL.Path, http.StatusSeeOther)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		h.ServeHTTP(w, r)
	})
}

func same(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

func (a *App) cookie(w http.ResponseWriter, name, value string) {
	c := &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: !a.Dev, SameSite: http.SameSiteLaxMode, MaxAge: 400 * 24 * 3600}
	if value == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (a *App) courses(r *http.Request) []*course.Course {
	if c, err := r.Cookie("in"); a.Dev || (err == nil && a.Invite != "" && same(c.Value, a.Invite)) {
		return a.all
	}
	return a.checked
}

// student returns the code in this browser, if we know it.
func (a *App) student(r *http.Request) (string, bool, error) {
	c, err := r.Cookie("student")
	if err != nil || len(c.Value) != 32 {
		return "", false, nil
	}
	ok, err := a.St.Known(c.Value)
	return c.Value, ok, err
}

type visit struct {
	c    *course.Course
	s    *learn.State
	code string
	ok   bool // has saved progress
}

func (a *App) in(h func(http.ResponseWriter, *http.Request, visit)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cs := a.courses(r)
		i := slices.IndexFunc(cs, func(c *course.Course) bool { return c.ID == r.PathValue("course") })
		if i < 0 {
			a.message(w, 404, "We don’t have that course", "The address may have a typo, or the course may have moved.")
			return
		}
		v := visit{c: cs[i]}
		if v.c.Count() == 0 {
			// Only testers' links open this early, so there's nowhere to send people yet.
			a.render(w, 200, "message", view{Title: v.c.Name + " opens soon", Data: "stay",
				Note: "A teacher is checking the first capsules now. If you were invited to test, open the link you were sent."})
			return
		}
		var err error
		if v.code, v.ok, err = a.student(r); err != nil {
			a.fail(w, err)
			return
		}
		var ev []learn.Event
		if v.ok {
			if ev, err = a.St.Events(v.code, v.c.ID); err != nil {
				a.fail(w, err)
				return
			}
		}
		v.s = learn.Replay(v.c, ev)
		h(w, r, v)
	}
}

func (a *App) front(w http.ResponseWriter, r *http.Request) {
	cs := a.courses(r)
	if len(cs) == 1 {
		http.Redirect(w, r, "/c/"+cs[0].ID, http.StatusSeeOther)
		return
	}
	a.render(w, 200, "front", view{Title: a.Name, Data: cs})
}

func (a *App) home(w http.ResponseWriter, r *http.Request, v visit) {
	if !v.ok {
		a.St.Count(a.today(), "visits")
	}
	a.render(w, 200, "home", view{Title: v.c.Name, C: v.c, S: v.s, I: v.s.Next(), Saved: v.s.Count > 0})
}

func (a *App) learn(w http.ResponseWriter, r *http.Request, v visit) {
	i := v.s.Next()
	switch i.Kind {
	case learn.Review:
		a.render(w, 200, "review", view{Title: "Review: " + i.Topic.Name, C: v.c, S: v.s, I: i})
	case learn.Capsule:
		a.render(w, 200, "capsule", view{Title: i.Sub.Title, C: v.c, S: v.s, I: i})
	default:
		http.Redirect(w, r, "/c/"+v.c.ID, http.StatusSeeOther)
	}
}

func (a *App) quiz(w http.ResponseWriter, r *http.Request, v visit) {
	i := v.s.Next()
	if i.Kind == learn.Done {
		http.Redirect(w, r, "/c/"+v.c.ID, http.StatusSeeOther)
		return
	}
	a.render(w, 200, "quiz", view{Title: "Quiz: " + name(i), C: v.c, S: v.s, I: i, Passages: passages(i, nil)})
}

func name(i learn.Item) string {
	if i.Sub != nil {
		return i.Sub.Title
	}
	return i.Topic.Name
}

// passage is one question as a page shows it.
type passage struct {
	N, Of int
	Q     course.Question
	About *course.Subtopic // in a review
	Pick  int              // -1 is none
	Right bool
}

func passages(i learn.Item, picks []int) []passage {
	qs := i.Questions()
	var out []passage
	for n, q := range qs {
		p := passage{N: n, Of: len(qs), Q: q, Pick: -1}
		if i.Kind == learn.Review {
			p.About = i.Subs[n]
		}
		if n < len(picks) && picks[n] >= 0 && picks[n] < len(q.Options) {
			p.Pick = picks[n]
			p.Right = q.Options[p.Pick].Right
		}
		out = append(out, p)
	}
	return out
}

// answers reads a quiz form. It returns false if the form is for an earlier
// step, such as after a second tap or from an old tab.
func answers(r *http.Request, v visit) ([]int, bool) {
	i := v.s.Next()
	if n, err := strconv.Atoi(r.PostFormValue("step")); err != nil || n != v.s.Count || i.Kind == learn.Done {
		return nil, false
	}
	var picks []int
	for n := range i.Questions() {
		p, err := strconv.Atoi(r.PostFormValue("q" + strconv.Itoa(n)))
		if err != nil || p < 0 || p > 99 {
			p = -1
		}
		picks = append(picks, p)
	}
	return picks, true
}

func (a *App) mark(w http.ResponseWriter, r *http.Request, v visit) {
	picks, ok := answers(r, v)
	if !ok {
		to := "/learn"
		if v.ok && v.s.Last != nil {
			to = "/result"
		}
		http.Redirect(w, r, "/c/"+v.c.ID+to, http.StatusSeeOther)
		return
	}
	i := v.s.Next()
	e := i.Mark(picks)
	a.St.Count(a.today(), "quizzes")
	if !v.ok {
		// Nothing is stored until they say they're old enough.
		a.St.Count(a.today(), "first quizzes")
		a.render(w, 200, "result", view{Title: "How that went", C: v.c, S: v.s, I: i, Picks: picks, Right: e.Right, Passages: passages(i, picks)})
		return
	}
	if err := a.St.Add(v.code, v.c.ID, a.today(), v.s.Count, e); err != nil && !errors.Is(err, store.ErrTaken) {
		a.fail(w, err)
		return
	}
	http.Redirect(w, r, "/c/"+v.c.ID+"/result", http.StatusSeeOther)
}

// keep starts saving progress, beginning with the quiz just finished.
func (a *App) keep(w http.ResponseWriter, r *http.Request, v visit) {
	if v.ok {
		http.Redirect(w, r, "/c/"+v.c.ID+"/learn", http.StatusSeeOther)
		return
	}
	switch r.PostFormValue("age") {
	case "old enough":
	case "too young":
		a.message(w, 200, "Thanks for trying it", "This app is for students who are "+strconv.Itoa(v.c.MinAge)+" or older, so we can’t save your progress. We haven’t stored anything about you.")
		return
	default:
		a.message(w, 400, "One thing first", "Go back and choose your age, so we know whether we can save your progress.")
		return
	}
	picks, ok := answers(r, v)
	if !ok {
		http.Redirect(w, r, "/c/"+v.c.ID+"/learn", http.StatusSeeOther)
		return
	}
	if n, err := a.St.Students(); err != nil {
		a.fail(w, err)
		return
	} else if n >= a.MaxStudents {
		a.message(w, 503, "We’re full for now", "This is a small test, and every place is taken. Please try again in a few weeks.")
		return
	}
	b := make([]byte, 16)
	rand.Read(b)
	code := hex.EncodeToString(b)
	if err := a.St.Join(code, v.c.ID, a.today(), v.s.Next().Mark(picks)); err != nil {
		a.fail(w, err)
		return
	}
	a.St.Count(a.today(), "students")
	a.cookie(w, "student", code)
	http.Redirect(w, r, "/c/"+v.c.ID+"/learn", http.StatusSeeOther)
}

func (a *App) result(w http.ResponseWriter, r *http.Request, v visit) {
	i, ok := v.before()
	if !ok {
		http.Redirect(w, r, "/c/"+v.c.ID+"/learn", http.StatusSeeOther)
		return
	}
	a.render(w, 200, "result", view{Title: "How that went", C: v.c, S: v.s, I: i, Saved: true, Picks: v.s.Last.Picks,
		Right: v.s.Last.Right, Passages: passages(i, v.s.Last.Picks), Data: v.s.Next()})
}

// before rebuilds the item that the last quiz was about.
func (v visit) before() (learn.Item, bool) {
	e := v.s.Last
	if e == nil {
		return learn.Item{}, false
	}
	i := learn.Item{Kind: e.Kind, Level: e.Level, Second: e.Second, Quiz: e.Quiz & 1, Nth: e.Nth}
	if e.Kind == learn.Capsule {
		i.Sub = v.c.Sub(e.Sub)
		i.Topic = i.Sub.Topic
		return i, true
	}
	i.Topic = v.c.Topic(e.Topic)
	for _, id := range e.Subs {
		s := v.c.Sub(id)
		if s == nil {
			return i, false // withdrawn since
		}
		i.Subs = append(i.Subs, s)
	}
	return i, true
}

// do handles skipping, "too easy" and "too hard".
func (a *App) do(w http.ResponseWriter, r *http.Request, v visit) {
	what := r.PostFormValue("what")
	n, err := strconv.Atoi(r.PostFormValue("step"))
	if !v.ok || err != nil || n != v.s.Count || !slices.Contains([]string{learn.Skip, learn.Easier, learn.Harder}, what) {
		http.Redirect(w, r, "/c/"+v.c.ID+"/learn", http.StatusSeeOther)
		return
	}
	if err := a.St.Add(v.code, v.c.ID, a.today(), n, learn.Event{Kind: what}); err != nil && !errors.Is(err, store.ErrTaken) {
		a.fail(w, err)
		return
	}
	http.Redirect(w, r, "/c/"+v.c.ID+"/learn", http.StatusSeeOther)
}

func (a *App) erase(w http.ResponseWriter, r *http.Request) {
	code, ok, err := a.student(r)
	if err == nil && ok {
		err = a.St.Delete(code)
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	a.cookie(w, "student", "")
	a.message(w, 200, "Everything is deleted", "Your progress is gone from our database. You can start again whenever you like.")
}
