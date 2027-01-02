package learn

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	courses "learningcapsules/content"
	"learningcapsules/internal/course"
)

// made writes one subtopic file, with the right answers all in second place.
func made(id, title, builds string) *fstest.MapFile {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\nStatus: reviewed\nBuilds on: %s\n", id, title, builds)
	for _, l := range []string{"Basics", "Standard", "Exam level"} {
		fmt.Fprintf(&b, "\n## %s\n\n### Explanation\n\nAbout **%s**.\n\n### Another way\n\nAgain.\n", l, title)
		for _, q := range "AB" {
			fmt.Fprintf(&b, "\n### Quiz %c\n", q)
			for n := 1; n <= 3; n++ {
				fmt.Fprintf(&b, "\n**%d. %s %s %c%d?**\n\n- [ ] Sand<br>*No.*\n- [x] Tide<br>*Yes.*\n- [ ] Wind<br>*No.*\n", n, title, l, q, n)
			}
		}
	}
	b.WriteString("\n## Sources\n\n- Harbor office: https://example.org/\n")
	return &fstest.MapFile{Data: []byte(b.String())}
}

// harbor is nothing like an AP course: no units, and one topic that is a single
// idea with no subtopics. If this stops working, the program assumes too much.
func harbor(t *testing.T) *course.Course {
	t.Helper()
	c, err := course.Load(fstest.MapFS{
		"harbor/course.json": {Data: []byte(`{"name":"Harbor pilot, stage 1","language":"en","units":[{"topics":[{"id":"1","name":"Tides"},{"id":"2","name":"Buoys"}]}]}`)},
		"harbor/a.md":        made("1.1", "Why tides rise", "none"),
		"harbor/b.md":        made("1.2", "Reading a tide table", "1.1"),
		"harbor/c.md":        made("1.10", "Slack water", "1.2"),
		"harbor/buoys.md":    made("2", "What buoys mean", "none"),
	}, "harbor")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// answer gets the first n questions right.
func answer(i Item, n int) Event {
	var picks []int
	for k, q := range i.Questions() {
		pick := 0
		for o, a := range q.Options {
			if a.Right == (k < n) {
				pick = o
				break
			}
		}
		picks = append(picks, pick)
	}
	return i.Mark(picks)
}

func says(i Item) string {
	switch i.Kind {
	case Capsule:
		s := fmt.Sprintf("%s@%d%c", i.Sub.ID, i.Level, 'A'+i.Quiz)
		if i.Second {
			s += " again"
		}
		return s
	case Review:
		return fmt.Sprintf("review %s@%d of %d", i.Topic.ID, i.Level, len(i.Subs))
	}
	return i.Kind
}

func TestRules(t *testing.T) {
	c := harbor(t)
	// Each step is how many were right, or what was pressed, and what comes next.
	for name, steps := range map[string][]string{
		"easy":                      {"3", "1.2@2A", "3", "1.10@2A", "3", "review 1@2 of 3", "3", "2@1A", "3", "review 2@2 of 1", "1", "done"},
		"second try goes better":    {"1", "1.1@1B again", "2", "1.2@1A"},
		"all right on a second try": {"2", "1.1@1B again", "3", "1.2@2A"},
		"steps down":                {"0", "1.1@1B again", "1", "1.1@0A", "3", "1.2@1A"},
		"steps back to an earlier idea": {"3", "1.2@2A", "0", "1.2@2B again", "0", "1.2@1A", "0", "1.2@1B again", "0",
			"1.2@0A", "0", "1.2@0B again", "0", "1.1@0A", "3", "1.2@0A", "0", "1.2@0B again", "0", "1.10@0A"},
		"nothing earlier to go to": {"easier", "1.1@1A", "0", "1.1@1B again", "0", "1.1@0A", "0", "1.1@0B again", "0", "1.2@0A"},
		"too hard":                 {"3", "1.2@2A", "easier", "1.2@1A", "easier", "1.2@1A", "3", "1.10@2A"},
		"too hard on a retry":      {"0", "1.1@1B again", "easier", "1.1@0A", "3", "1.2@1A"},
		"too easy":                 {"0", "1.1@1B again", "2", "1.2@1A", "harder", "1.2@2A"},
		"skipping":                 {"skip", "1.2@1A", "3", "1.10@2A", "3", "review 1@2 of 2", "3", "2@1A", "3", "review 2@2 of 1", "3", "1.1@2A", "3", "done"},
		"a wrong review reopens":   {"3", "1.2@2A", "3", "1.10@2A", "3", "review 1@2 of 3", "2", "1.10@2B", "3", "2@1A"},
	} {
		s := Replay(c, nil)
		if got := says(s.Next()); got != "1.1@1A" {
			t.Fatalf("starts with %s", got)
		}
		var ev []Event
		for n := 0; n < len(steps); n += 2 {
			switch k := steps[n]; k {
			case Skip, Easier, Harder:
				ev = append(ev, Event{Kind: k})
			default:
				ev = append(ev, answer(s.Next(), int(k[0]-'0')))
			}
			s = Replay(c, ev)
			if got := says(s.Next()); got != steps[n+1] {
				t.Errorf("%s: step %d: after %q got %s, want %s", name, n/2+1, steps[n], got, steps[n+1])
				break
			}
			if i := s.Next(); i.Kind != Done && i.Why == "" {
				t.Errorf("%s: step %d gives no reason", name, n/2+1)
			}
		}
	}
}

// Pretend students go through each course. Everyone must cover every subtopic,
// and the easy and mixed ones must finish it.
func TestPretendStudents(t *testing.T) {
	all, err := course.LoadAll(courses.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range append(all, harbor(t)) {
		for name, right := range map[string]func(Item, int) int{
			"easy":  func(i Item, _ int) int { return len(i.Questions()) },
			"hard":  func(i Item, _ int) int { return map[bool]int{true: 2, false: 0}[i.Level == 0 && i.Second] },
			"mixed": func(i Item, n int) int { return len(i.Questions()) * []int{3, 2, 3, 1, 3}[n%5] / 3 },
		} {
			var ev []Event
			s := Replay(c, nil)
			n, covered := 0, 0
			for ; n < 40*c.Count() && s.Next().Kind != Done; n++ {
				if covered == 0 && s.Finished() == c.Count() {
					covered = n
				}
				i := s.Next()
				if len(i.Questions()) == 0 {
					t.Fatalf("%s, %s: %s has no questions", c.ID, name, says(i))
				}
				ev = append(ev, answer(i, right(i, n)))
				s = Replay(c, ev)
			}
			t.Logf("%s, %s: %d steps, every subtopic covered after %d, finished: %v", c.ID, name, n, covered, s.Next().Kind == Done)
			if s.Finished() != c.Count() {
				t.Errorf("%s, %s: covered %d of %d subtopics", c.ID, name, s.Finished(), c.Count())
			}
			if name != "hard" && s.Next().Kind != Done {
				t.Errorf("%s, %s: never finishes, still at %s", c.ID, name, says(s.Next()))
			}
			for _, tp := range c.Topics() {
				if len(tp.Subs) == 0 {
					continue
				}
				word, level := s.Topic(tp)
				if name == "easy" && (word != Solid || level != course.TopLevel) || name == "hard" && (word == Solid || level != 0) {
					t.Errorf("%s, %s: topic %s ends %s at level %d", c.ID, name, tp.ID, word, level)
				}
			}
		}
	}
}

func TestAChangedCourseKeepsProgress(t *testing.T) {
	c := harbor(t)
	s := Replay(c, nil)
	ev := []Event{answer(s.Next(), 3)}
	ev = append(ev, answer(Replay(c, ev).Next(), 0))
	less := c.Only(func(u *course.Subtopic) bool { return u.ID != "1.2" })
	if got := says(Replay(less, ev).Next()); got != "1.10@2A" {
		t.Errorf("after 1.2 is withdrawn, got %s", got)
	}
}
