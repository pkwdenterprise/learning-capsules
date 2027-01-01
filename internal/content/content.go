// Package content reads and checks capsule files. It knows nothing about any
// particular course: limits that differ between courses come from the caller.
package content

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var Levels = []string{"Basics", "Standard", "Exam level"}

type Option struct {
	Text, Why string
	Right     bool
}

type Question struct {
	Text    string
	Options []Option
}

type Capsule struct {
	Level       string
	Explanation string
	AnotherWay  string
	Quizzes     [2][]Question
}

type Subtopic struct {
	ID, Title, Status, BuildsOn string
	Capsules                    []Capsule
	Sources                     []string
}

var (
	titleRE    = regexp.MustCompile(`^# (\S+) (.+)$`)
	questionRE = regexp.MustCompile(`^\*\*\d+\. (.+)\*\*$`)
	optionRE   = regexp.MustCompile(`^- \[([ x])\] (.+?)<br>\*(.+)\*$`)
)

// Load reads one subtopic file.
func Load(path string) (*Subtopic, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(b))
}

// Parse reads a subtopic from text.
func Parse(text string) (*Subtopic, error) {
	s := &Subtopic{}
	part, sources := "", false
	for n, line := range strings.Split(text, "\n") {
		bad := func(what string) error { return fmt.Errorf("line %d: %s: %q", n+1, what, line) }
		var c *Capsule
		if len(s.Capsules) > 0 {
			c = &s.Capsules[len(s.Capsules)-1]
		}
		switch {
		case strings.HasPrefix(line, "# "):
			m := titleRE.FindStringSubmatch(line)
			if m == nil || s.ID != "" {
				return nil, bad("unexpected title")
			}
			s.ID, s.Title = m[1], m[2]
		case strings.HasPrefix(line, "### "):
			part = line[4:]
			if c == nil || sources {
				return nil, bad("section outside a level")
			}
			switch part {
			case "Explanation", "Another way", "Quiz A", "Quiz B":
			default:
				return nil, bad("unknown section")
			}
		case strings.HasPrefix(line, "## "):
			part = ""
			if line == "## Sources" {
				sources = true
			} else {
				s.Capsules = append(s.Capsules, Capsule{Level: line[3:]})
			}
		case sources:
			if strings.HasPrefix(line, "- ") {
				s.Sources = append(s.Sources, line[2:])
			}
		case c == nil:
			if v, ok := strings.CutPrefix(line, "Status: "); ok {
				s.Status = v
			} else if v, ok := strings.CutPrefix(line, "Builds on: "); ok {
				s.BuildsOn = v
			}
		case part == "Explanation":
			c.Explanation += line + "\n"
		case part == "Another way":
			c.AnotherWay += line + "\n"
		case part == "Quiz A" || part == "Quiz B":
			q := &c.Quizzes[0]
			if part == "Quiz B" {
				q = &c.Quizzes[1]
			}
			if m := questionRE.FindStringSubmatch(line); m != nil {
				*q = append(*q, Question{Text: m[1]})
			} else if m := optionRE.FindStringSubmatch(line); m != nil {
				if len(*q) == 0 {
					return nil, bad("answer before a question")
				}
				last := &(*q)[len(*q)-1]
				last.Options = append(last.Options, Option{Text: m[2], Why: m[3], Right: m[1] == "x"})
			} else if strings.TrimSpace(line) != "" {
				return nil, bad("can't read this quiz line")
			}
		}
	}
	return s, nil
}

// Rules are the limits a course sets for its capsules.
type Rules struct {
	Questions, Options   int // in each quiz, in each question
	MinWords, MaxWords   int // main explanation
	MinSecond, MaxSecond int // second explanation
	NotOnExam            []string
}

// Check lists everything wrong with a subtopic.
func (s *Subtopic) Check(r Rules) []string {
	var out []string
	add := func(f string, a ...any) { out = append(out, s.ID+": "+fmt.Sprintf(f, a...)) }
	if s.ID == "" || s.Title == "" || s.Status == "" || s.BuildsOn == "" {
		add("needs a number, title, status and what it builds on")
	}
	if len(s.Sources) == 0 {
		add("has no sources")
	}
	for _, src := range s.Sources {
		if !strings.Contains(src, "https://") {
			add("source has no link: %s", src)
		}
	}
	if len(s.Capsules) != len(Levels) {
		add("has %d levels, needs %d", len(s.Capsules), len(Levels))
		return out
	}
	seen := map[string]bool{}
	for i, c := range s.Capsules {
		if c.Level != Levels[i] {
			add("level %d is %q, needs %q", i+1, c.Level, Levels[i])
		}
		if n := len(strings.Fields(c.Explanation)); n < r.MinWords || n > r.MaxWords {
			add("%s: explanation has %d words, needs %d to %d", c.Level, n, r.MinWords, r.MaxWords)
		}
		if n := len(strings.Fields(c.AnotherWay)); n < r.MinSecond || n > r.MaxSecond {
			add("%s: second explanation has %d words, needs %d to %d", c.Level, n, r.MinSecond, r.MaxSecond)
		}
		for k, quiz := range c.Quizzes {
			where := fmt.Sprintf("%s, quiz %c", c.Level, 'A'+k)
			if len(quiz) != r.Questions {
				add("%s: has %d questions, needs %d", where, len(quiz), r.Questions)
			}
			for j, q := range quiz {
				at := fmt.Sprintf("%s, question %d", where, j+1)
				if seen[q.Text] {
					add("%s: repeats an earlier question", at)
				}
				seen[q.Text] = true
				right, texts := 0, map[string]bool{}
				all := q.Text
				for _, o := range q.Options {
					if o.Right {
						right++
					}
					if texts[o.Text] {
						add("%s: has the same answer twice", at)
					}
					texts[o.Text] = true
					all += " " + o.Text
				}
				if len(q.Options) != r.Options || right != 1 {
					add("%s: has %d answers and %d right, needs %d and 1", at, len(q.Options), right, r.Options)
				}
				low := strings.ToLower(all)
				for _, w := range append([]string{"all of the above", "none of the above"}, r.NotOnExam...) {
					if regexp.MustCompile(`\b` + regexp.QuoteMeta(strings.ToLower(w)) + `\b`).MatchString(low) {
						add("%s: uses %q", at, w)
					}
				}
			}
		}
	}
	return out
}
