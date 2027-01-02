package app

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	courses "learningcapsules/content"
	"learningcapsules/internal/course"
	"learningcapsules/internal/store"
)

// Set TEST_DATABASE_URL to run on Postgres, but only on a scratch database.
func open(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if dsn := os.Getenv("TEST_DATABASE_URL"); dsn != "" {
		st, err = store.OpenPostgres(dsn)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

type browser struct {
	t *testing.T
	c *http.Client
	u string
}

func (b *browser) read(r *http.Response, err error) string {
	b.t.Helper()
	if err != nil {
		b.t.Fatal(err)
	}
	defer r.Body.Close()
	x, _ := io.ReadAll(r.Body)
	return string(x)
}
func (b *browser) get(p string) string { b.t.Helper(); return b.read(b.c.Get(b.u + p)) }
func (b *browser) post(p string, kv ...string) string {
	b.t.Helper()
	v := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return b.read(b.c.PostForm(b.u+p, v))
}
func (b *browser) want(page string, parts ...string) {
	b.t.Helper()
	for _, p := range parts {
		if not, ok := strings.CutPrefix(p, "!"); ok == strings.Contains(page, strings.TrimPrefix(not, "!")) {
			b.t.Fatalf("expected %q in:\n%s", p, page)
		}
	}
}

func start(t *testing.T, o Options) *browser {
	all, err := course.LoadAll(courses.Files)
	if err != nil {
		t.Fatal(err)
	}
	o.Name, o.Operator, o.Support = "Capsules", "Op", "op@example.com"
	srv := httptest.NewServer(New(o, open(t), all).Handler())
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return &browser{t, &http.Client{Jar: jar}, srv.URL}
}

var (
	rightRE = regexp.MustCompile(`data-right><input type="radio" name="(q\d)" value="(\d)"`)
	stepRE  = regexp.MustCompile(`name="step" value="(\d+)"`)
)

// key returns a quiz form with every answer right.
func key(t *testing.T, page string) []string {
	t.Helper()
	m := stepRE.FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no quiz in:\n%s", page)
	}
	form := []string{"step", m[1]}
	for _, a := range rightRE.FindAllStringSubmatch(page, -1) {
		form = append(form, a[1], a[2])
	}
	return form
}

func TestStudent(t *testing.T) {
	b := start(t, Options{Dev: true, MaxStudents: 1 << 30, AdminPass: "secret"})
	c := "/c/ap-psychology"
	b.want(b.get("/"), "Start the first capsule", "Free through May 14, 2027", "College Board")
	b.want(b.get(c+"/learn"), "Not yet checked by a teacher", "Take the one-minute quiz")
	form := key(t, b.get(c+"/quiz"))
	if len(form) != 8 {
		t.Fatalf("expected three right answers: %v", form)
	}
	b.want(b.post(c+"/quiz", form...), "3 of 3 right", "How old are you?")
	b.want(b.get(c+"/learn"), "This is where the course begins") // nothing was kept
	b.want(b.post(c+"/keep", append(form, "age", "too young")...), "13 or older", "haven’t stored anything")
	b.want(b.post(c+"/keep", form...), "choose your age")
	b.want(b.get(c+"/learn"), "This is where the course begins")

	b.want(b.post(c+"/keep", append(form, "age", "old enough")...), "You got every question right", "Exam level")
	// The same form again, as a second tap would send it, changes nothing.
	b.want(b.post(c+"/quiz", form...), "3 of 3 right", "Keep going")
	b.want(b.get(c), "1 of ")
	wrong := key(t, b.get(c+"/quiz"))[:2]
	b.want(b.post(c+"/quiz", wrong...), "0 of 3 right", "explained another way", "You didn’t answer this one")
	b.want(b.post(c+"/do", "step", "2", "what", "easier"), "You asked for something easier", "Standard")
	b.want(b.post(c+"/do", "step", "2", "what", "easier"), "You asked for something easier", "Standard")
	b.want(b.post(c+"/do", "step", "3", "what", "skip"), "didn’t count")
	b.want(b.post(c+"/do", "step", "4", "what", "delete all"), "didn’t count")

	r, _ := http.NewRequest("GET", b.u+"/admin", nil)
	b.want(b.read(b.c.Do(r)), "Sign in")
	r.SetBasicAuth("x", "secret")
	b.want(b.read(b.c.Do(r)), "students have saved progress", "AP Psychology")

	b.want(b.get("/privacy"), "Yes, delete my progress")
	b.want(b.post("/delete"), "Everything is deleted")
	b.want(b.get(c), "Start the first capsule")
	b.want(b.get("/privacy"), "!Yes, delete my progress")
}

func TestUncheckedCapsulesNeedAnInvitation(t *testing.T) {
	b := start(t, Options{Invite: "a-long-code", MaxStudents: 9})
	// The test server has no https, so the invitation is sent by hand.
	ask := func(code string) string {
		r, _ := http.NewRequest("GET", b.u+"/c/ap-psychology/learn", nil)
		r.AddCookie(&http.Cookie{Name: "in", Value: code})
		return b.read(b.c.Do(r))
	}
	checked := strings.Contains(ask("wrong"), "Take the one-minute quiz")
	if p := ask("wrong"); strings.Contains(p, "Not yet checked") || !checked && !strings.Contains(p, "opens soon") {
		t.Fatalf("someone without an invitation saw:\n%s", p)
	}
	if p := ask("wrong"); !checked && strings.Contains(p, "Go to the start") {
		t.Fatal("the button would only lead back to the same page")
	}
	b.want(ask("a-long-code"), "Take the one-minute quiz")
	r, err := http.DefaultTransport.RoundTrip(httptest.NewRequest("GET", b.u+"/c/ap-psychology?in=a-long-code", nil))
	if err != nil {
		t.Fatal(err)
	}
	if k := r.Header.Get("Set-Cookie"); !strings.HasPrefix(k, "in=a-long-code") || !strings.Contains(k, "Secure") || r.Header.Get("Location") != "/c/ap-psychology" {
		t.Fatalf("the link sets %q and goes to %q", k, r.Header.Get("Location"))
	}
}

func TestFull(t *testing.T) {
	b := start(t, Options{Dev: true, MaxStudents: 0})
	form := key(t, b.get("/c/ap-psychology/quiz"))
	b.want(b.post("/c/ap-psychology/keep", append(form, "age", "old enough")...), "We’re full for now")
}

// Every capsule at every level must turn into a page without leftovers.
func TestEveryPageOfContent(t *testing.T) {
	all, err := course.LoadAll(courses.Files)
	if err != nil {
		t.Fatal(err)
	}
	stray := regexp.MustCompile(`\*\*|\[x\]|raw HTML omitted|<p>\|`)
	for _, c := range all {
		for _, tp := range c.Topics() {
			for _, s := range tp.Subs {
				for l, k := range s.Levels {
					text := string(k.Explanation + k.AnotherWay)
					for _, quiz := range k.Quizzes {
						for _, q := range quiz {
							text += string(q.Text)
							for _, o := range q.Options {
								text += string(o.Text + o.Why)
							}
						}
					}
					if m := stray.FindString(text); m != "" {
						t.Errorf("%s %s level %d shows a stray %q", c.ID, s.ID, l, m)
					}
				}
			}
		}
	}
}
