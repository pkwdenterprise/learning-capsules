// Learning capsules: one small idea, a one-minute quiz, and the next capsule
// chosen by how it went. One program serves every course.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // so time zones work in a bare container

	courses "learningcapsules/content"
	"learningcapsules/internal/app"
	"learningcapsules/internal/course"
	"learningcapsules/internal/store"
)

func env(k, def string) string {
	// Values pasted into a dashboard often bring their quotes along.
	if v := strings.TrimSpace(strings.Trim(strings.TrimSpace(os.Getenv(k)), `"'`)); v != "" {
		return v
	}
	return def
}

func main() {
	if err := run(); err != nil {
		if env("VERCEL", "") != "" {
			err = explain(err)
		}
		fmt.Fprintln(os.Stderr, "capsules:", err)
		os.Exit(1)
	}
}

// explain answers every request with what is still missing, so a first deploy
// shows a to-do list instead of a crash page. Errors that reach here must name
// settings, never values, because anyone can open the page.
func explain(err error) error {
	slog.Error("not set up yet", "err", err)
	return http.ListenAndServe(":"+env("PORT", "8080"), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "This site isn't set up yet.\n\n"+err.Error(), http.StatusServiceUnavailable)
	}))
}

func run() error {
	dev := flag.Bool("dev", false, "try it on this computer, with every capsule open and nothing kept")
	flag.Parse()

	all, err := course.LoadAll(courses.Files)
	if err != nil {
		return err
	}
	o := app.Options{Name: env("APP_NAME", "Capsules"), Operator: env("OPERATOR_NAME", ""), Support: env("SUPPORT_EMAIL", ""),
		AdminPass: env("ADMIN_PASSWORD", ""), Invite: env("INVITE_CODE", ""), Dev: *dev}
	if o.MaxStudents, err = strconv.Atoi(env("MAX_STUDENTS", "200")); err != nil {
		return errors.New("MAX_STUDENTS must be a number")
	}
	port := env("PORT", "8080")
	addr := ":" + port
	var st *store.Store
	if *dev {
		addr = "127.0.0.1:" + port
		o.Operator, o.Support, o.AdminPass = env("OPERATOR_NAME", "Your Name"), env("SUPPORT_EMAIL", "help@example.com"), env("ADMIN_PASSWORD", "dev")
		dir, err := os.MkdirTemp("", "capsules-dev-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		if st, err = store.Open(filepath.Join(dir, "capsules.db")); err != nil {
			return err
		}
	} else {
		need := []string{"OPERATOR_NAME", "SUPPORT_EMAIL", "ADMIN_PASSWORD"}
		if env("VERCEL", "") != "" {
			need = append(need, "DATABASE_URL") // no files are kept there
		}
		var missing []string
		for _, k := range need {
			if env(k, "") == "" {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("set these first: %s\n(to try it without any of them, run with -dev)", strings.Join(missing, ", "))
		}
		if _, err := mail.ParseAddress(o.Support); err != nil {
			return errors.New("SUPPORT_EMAIL is not an email address")
		}
		if len(o.AdminPass) < 12 {
			return errors.New("ADMIN_PASSWORD must be at least 12 characters")
		}
		if o.Invite != "" && len(o.Invite) < 8 {
			return errors.New("INVITE_CODE must be at least 8 characters")
		}
		if dsn := env("DATABASE_URL", ""); dsn != "" {
			st, err = store.OpenPostgres(dsn)
		} else {
			dir := env("DATA_DIR", "data")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			st, err = store.Open(filepath.Join(dir, "capsules.db"))
		}
		if err != nil {
			return err
		}
	}
	defer st.Close()

	srv := &http.Server{Addr: addr, Handler: app.New(o, st, all).Handler(), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-ctx.Done()
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		srv.Shutdown(c)
	}()
	if *dev {
		fmt.Printf("\n  Student   http://localhost:%s\n  Results   http://localhost:%s/admin (any name, password %q)\n\n", port, port, o.AdminPass)
	}
	slog.Info("running", "courses", len(all))
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
