// Package course loads courses from their files. Nothing here knows about any
// particular subject or exam.
package course

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"learningcapsules/internal/content"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

type Course struct {
	ID        string
	Name      string `json:"name"`
	Language  string `json:"language"`
	Exam      string `json:"exam"`       // 2027-05-14, or empty
	FreeUntil string `json:"free_until"` // the last free day, or empty
	MinAge    int    `json:"min_age"`
	Notice    string `json:"notice"`
	Units     []Unit `json:"units"`

	subs   map[string]*Subtopic
	topics map[string]*Topic
}

// Unit has no name in a course too small to need units.
type Unit struct {
	Name   string   `json:"name"`
	Topics []*Topic `json:"topics"`
}

type Topic struct {
	ID   string      `json:"id"`
	Name string      `json:"name"`
	Unit int         `json:"-"` // counted from 1
	Subs []*Subtopic `json:"-"`
}

type Subtopic struct {
	ID, Title string
	Topic     *Topic
	Reviewed  bool
	BuildsOn  []string
	Levels    []Capsule // easiest first
	Sources   []template.HTML
}

type Capsule struct {
	Explanation, AnotherWay template.HTML
	Minutes                 int // at a pace for learning, not skimming
	Quizzes                 [2][]Question
}

type Question struct {
	Text    template.HTML
	Options []Option
}

type Option struct {
	Text, Why template.HTML
	Right     bool
}

// LevelName is what students see.
func LevelName(l int) string { return content.Levels[l] }

// TopLevel is the hardest level.
var TopLevel = len(content.Levels) - 1

var md = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Linkify))

// block turns markdown into HTML. Goldmark leaves out any raw HTML in it.
func block(s string) template.HTML {
	var b bytes.Buffer
	if err := md.Convert([]byte(s), &b); err != nil {
		panic(err) // can't happen when writing to memory
	}
	h := strings.ReplaceAll(b.String(), "<table>", `<div class="table" tabindex="0"><table>`)
	return template.HTML(strings.ReplaceAll(h, "</table>", "</table></div>"))
}

func inline(s string) template.HTML {
	// Without this, an answer such as "1. Mass" or "- 5" would become a list.
	h := strings.TrimSpace(string(block("\u2060" + s)))
	h = strings.TrimSuffix(strings.TrimPrefix(h, "<p>"), "</p>")
	return template.HTML(strings.Replace(h, "\u2060", "", 1))
}

// LoadAll reads every folder that has a course.json.
func LoadAll(files fs.FS) ([]*Course, error) {
	names, err := fs.Glob(files, "*/course.json")
	if err != nil {
		return nil, err
	}
	var out []*Course
	for _, n := range names {
		c, err := Load(files, path.Dir(n))
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no courses found")
	}
	return out, nil
}

// Load reads one course. A file's place in the course comes from its number.
func Load(files fs.FS, dir string) (*Course, error) {
	c := &Course{ID: dir, subs: map[string]*Subtopic{}, topics: map[string]*Topic{}}
	b, err := fs.ReadFile(files, path.Join(dir, "course.json"))
	if err != nil {
		return nil, err
	}
	bad := func(f string, a ...any) error { return fmt.Errorf(dir+": "+f, a...) }
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(c); err != nil {
		return nil, bad("course.json: %w", err)
	}
	if c.Name == "" || c.Language == "" {
		return nil, bad("course.json needs a name and a language")
	}
	for _, day := range []string{c.Exam, c.FreeUntil} {
		if _, err := time.Parse(time.DateOnly, day); day != "" && err != nil {
			return nil, bad("dates must look like 2027-05-14, got %q", day)
		}
	}
	for i := range c.Units {
		for _, t := range c.Units[i].Topics {
			if t.ID == "" || t.Name == "" || c.topics[t.ID] != nil {
				return nil, bad("topic %q needs a name and a number of its own", t.ID)
			}
			t.Unit = i + 1
			c.topics[t.ID] = t
		}
	}
	err = fs.WalkDir(files, dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || path.Ext(p) != ".md" {
			return err
		}
		text, err := fs.ReadFile(files, p)
		if err != nil {
			return err
		}
		s, err := content.Parse(string(text))
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		return c.add(p, s)
	})
	if err != nil {
		return nil, err
	}
	for _, t := range c.topics {
		slices.SortFunc(t.Subs, func(a, b *Subtopic) int { return compareIDs(a.ID, b.ID) })
	}
	return c, nil
}

func (c *Course) add(p string, s *content.Subtopic) error {
	bad := func(f string, a ...any) error { return fmt.Errorf(p+": "+f, a...) }
	// A topic that is one idea has no subtopics, so the file has the topic's own number.
	t := c.topics[s.ID]
	if i := strings.LastIndex(s.ID, "."); t == nil && i > 0 {
		t = c.topics[s.ID[:i]]
	}
	if t == nil {
		return bad("course.json has no topic for %q", s.ID)
	}
	if c.subs[s.ID] != nil {
		return bad("another file already has number %s", s.ID)
	}
	if len(s.Capsules) != len(content.Levels) {
		return bad("needs %d levels, has %d", len(content.Levels), len(s.Capsules))
	}
	o := &Subtopic{ID: s.ID, Title: s.Title, Topic: t, Reviewed: s.Status == "reviewed"}
	if s.BuildsOn != "none" && s.BuildsOn != "" {
		o.BuildsOn = strings.Split(s.BuildsOn, ", ")
	}
	for _, k := range s.Capsules {
		n := Capsule{Explanation: block(k.Explanation), AnotherWay: block(k.AnotherWay),
			Minutes: max(1, (len(strings.Fields(k.Explanation))+70)/140)}
		for i, quiz := range k.Quizzes {
			if len(quiz) == 0 {
				return bad("%s: quiz %c is empty", k.Level, 'A'+i)
			}
			for _, q := range quiz {
				u, right := Question{Text: inline(q.Text)}, 0
				for _, a := range q.Options {
					u.Options = append(u.Options, Option{Text: inline(a.Text), Why: inline(a.Why), Right: a.Right})
					if a.Right {
						right++
					}
				}
				if right != 1 {
					return bad("%s: %q has %d right answers", k.Level, q.Text, right)
				}
				n.Quizzes[i] = append(n.Quizzes[i], u)
			}
		}
		o.Levels = append(o.Levels, n)
	}
	for _, src := range s.Sources {
		o.Sources = append(o.Sources, inline(src))
	}
	c.subs[s.ID] = o
	t.Subs = append(t.Subs, o)
	return nil
}

// compareIDs puts 1.2 before 1.10.
func compareIDs(a, b string) int {
	return slices.CompareFunc(strings.Split(a, "."), strings.Split(b, "."), func(x, y string) int {
		m, e1 := strconv.Atoi(x)
		n, e2 := strconv.Atoi(y)
		if e1 != nil || e2 != nil {
			return strings.Compare(x, y)
		}
		return m - n
	})
}

func (c *Course) Sub(id string) *Subtopic { return c.subs[id] }
func (c *Course) Topic(id string) *Topic  { return c.topics[id] }

// Topics lists every topic in order.
func (c *Course) Topics() []*Topic {
	var out []*Topic
	for _, u := range c.Units {
		out = append(out, u.Topics...)
	}
	return out
}

// Count is how many subtopics can be studied.
func (c *Course) Count() int { return len(c.subs) }

// Only returns the course with just the subtopics that keep accepts.
func (c *Course) Only(keep func(*Subtopic) bool) *Course {
	o := *c
	o.subs, o.topics, o.Units = map[string]*Subtopic{}, map[string]*Topic{}, nil
	for _, u := range c.Units {
		v := Unit{Name: u.Name}
		for _, t := range u.Topics {
			n := &Topic{ID: t.ID, Name: t.Name, Unit: t.Unit}
			for _, s := range t.Subs {
				if keep(s) {
					k := *s
					k.Topic = n
					n.Subs = append(n.Subs, &k)
					o.subs[s.ID] = &k
				}
			}
			v.Topics = append(v.Topics, n)
			o.topics[t.ID] = n
		}
		o.Units = append(o.Units, v)
	}
	return &o
}
