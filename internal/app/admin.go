package app

import (
	"html/template"
	"net/http"
	"slices"

	"learningcapsules/internal/course"
	"learningcapsules/internal/learn"
)

var events = []string{"visits", "first quizzes", "students", "quizzes"}

type missed struct {
	Sub       *course.Subtopic
	Level     int
	Text      template.HTML
	Wrong, Of int
	Percent   int
}

type report struct {
	C       *course.Course
	Quizzes int
	Missed  []missed // the worst first
}

// admin shows totals. Nothing on it leads back to one student.
func (a *App) admin(w http.ResponseWriter, r *http.Request) {
	_, pass, _ := r.BasicAuth()
	if a.AdminPass == "" || !same(pass, a.AdminPass) {
		w.Header().Set("WWW-Authenticate", `Basic realm="results"`)
		http.Error(w, "Sign in with any name and the admin password.", 401)
		return
	}
	students, err := a.St.Students()
	if err != nil {
		a.fail(w, err)
		return
	}
	days, n, err := a.St.Counts()
	if err != nil {
		a.fail(w, err)
		return
	}
	type row struct {
		Day string
		N   []int
	}
	var rows []row
	for _, d := range days[:min(len(days), 30)] {
		k := row{Day: d}
		for _, e := range events {
			k.N = append(k.N, n[d][e])
		}
		rows = append(rows, k)
	}
	var reports []report
	for _, c := range a.all {
		p := report{C: c}
		type at struct {
			sub            string
			level, quiz, n int
		}
		seen := map[at]*missed{}
		err := a.St.Each(c.ID, func(e learn.Event) {
			if e.Kind != learn.Capsule && e.Kind != learn.Review {
				return
			}
			p.Quizzes++
			for k, pick := range e.Picks {
				if pick < 0 {
					continue // not answered, which isn't the same as wrong
				}
				w := at{e.Sub, e.Level, e.Quiz & 1, k}
				if e.Kind == learn.Review {
					if k >= len(e.Subs) {
						continue
					}
					w.sub, w.n = e.Subs[k], e.Nth
				}
				s := c.Sub(w.sub)
				if s == nil || w.level < 0 || w.level > course.TopLevel {
					continue
				}
				qs := s.Levels[w.level].Quizzes[w.quiz]
				w.n %= len(qs)
				q := qs[w.n]
				if seen[w] == nil {
					seen[w] = &missed{Sub: s, Level: w.level, Text: q.Text}
				}
				seen[w].Of++
				if pick >= len(q.Options) || !q.Options[pick].Right {
					seen[w].Wrong++
				}
			}
		})
		if err != nil {
			a.fail(w, err)
			return
		}
		for _, m := range seen {
			if m.Wrong > 0 {
				m.Percent = 100 * m.Wrong / m.Of
				p.Missed = append(p.Missed, *m)
			}
		}
		slices.SortFunc(p.Missed, func(x, y missed) int {
			if x.Percent != y.Percent {
				return y.Percent - x.Percent
			}
			return y.Of - x.Of
		})
		p.Missed = p.Missed[:min(len(p.Missed), 25)]
		reports = append(reports, p)
	}
	a.render(w, 200, "admin", view{Title: "Results", Data: map[string]any{"Students": students, "Events": events, "Rows": rows, "Reports": reports}})
}
