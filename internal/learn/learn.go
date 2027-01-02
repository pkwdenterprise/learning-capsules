// Package learn decides what a student gets next. The rules are fixed and the
// same for every course, so the same results always lead to the same capsule.
// They're written out in docs/user-stories.md, story S7.
package learn

import (
	"fmt"

	"learningcapsules/internal/course"
)

// What can come next.
const (
	Capsule = "capsule"
	Review  = "review"
	Done    = "done"
)

// What a student can do. Capsule and Review are also events: a finished quiz.
const (
	Skip   = "skip"
	Easier = "easier"
	Harder = "harder"
)

// Event is one thing a student did. Everything else is worked out from these.
type Event struct {
	Kind   string `json:"k"`
	Sub    string `json:"s,omitempty"`
	Topic  string `json:"t,omitempty"`
	Level  int    `json:"l"`
	Second bool   `json:"2,omitempty"`
	Quiz   int    `json:"q,omitempty"` // which of the two quizzes
	Picks  []int  `json:"p,omitempty"` // the answers chosen; -1 is none
	Right  int    `json:"r,omitempty"`
	// For a review: the subtopic behind each question, which question of its
	// quiz it was, and whether the answer was wrong.
	Subs  []string `json:"ss,omitempty"`
	Nth   int      `json:"n,omitempty"`
	Wrong []string `json:"w,omitempty"`
}

// Item is what comes next, and why.
type Item struct {
	Kind   string
	Sub    *course.Subtopic
	Topic  *course.Topic
	Level  int
	Second bool // another try, explained differently
	Quiz   int
	Subs   []*course.Subtopic // the subtopics a review asks about
	Nth    int
	Why    string
}

// Questions are the ones this item asks.
func (i Item) Questions() []course.Question {
	switch i.Kind {
	case Capsule:
		return i.Sub.Levels[i.Level].Quizzes[i.Quiz]
	case Review:
		var out []course.Question
		for _, s := range i.Subs {
			q := s.Levels[i.Level].Quizzes[i.Quiz]
			out = append(out, q[i.Nth%len(q)])
		}
		return out
	}
	return nil
}

// Mark turns a student's answers into an event.
func (i Item) Mark(picks []int) Event {
	e := Event{Kind: i.Kind, Level: i.Level, Second: i.Second, Quiz: i.Quiz, Topic: i.Topic.ID, Nth: i.Nth, Picks: picks}
	if i.Sub != nil {
		e.Sub = i.Sub.ID
	}
	for n, q := range i.Questions() {
		ok := n < len(picks) && picks[n] >= 0 && picks[n] < len(q.Options) && q.Options[picks[n]].Right
		if ok {
			e.Right++
		}
		if i.Kind == Review {
			e.Subs = append(e.Subs, i.Subs[n].ID)
			if !ok {
				e.Wrong = append(e.Wrong, i.Subs[n].ID)
			}
		}
	}
	return e
}

type sub struct {
	best  int // hardest level finished, or -1
	open  bool
	stuck bool
	later int // times put off, by skipping or by being stuck
	tries map[int]int
}

type topic struct {
	level    int
	touched  bool
	reviews  int
	skipped  bool
	passed   bool // the last exam level review went well
	hasLevel bool
}

type try struct {
	sub    string
	level  int
	second bool
}

// State is where a student stands in one course.
type State struct {
	c      *course.Course
	subs   map[string]*sub
	topics map[string]*topic
	order  []string // topics in the order they were started
	now    *try     // a subtopic still being worked on
	back   string   // the subtopic to return to after an earlier one
	why    string
	lastIn string // the topic of the last quiz
	nudged bool   // since the last quiz
	Count  int    // events so far
	Last   *Event // the last quiz
}

// Replay works out a student's state from everything they did. Events about
// subtopics the course no longer has are passed over.
func Replay(c *course.Course, events []Event) *State {
	s := &State{c: c, subs: map[string]*sub{}, topics: map[string]*topic{}}
	for _, t := range c.Topics() {
		s.topics[t.ID] = &topic{}
		for _, u := range t.Subs {
			s.subs[u.ID] = &sub{best: -1, tries: map[int]int{}}
		}
	}
	for i := range events {
		s.apply(&events[i])
		s.Count++
	}
	return s
}

func (s *State) apply(e *Event) {
	switch e.Kind {
	case Capsule:
		if s.subs[e.Sub] == nil || e.Level < 0 || e.Level > course.TopLevel {
			return
		}
		s.Last, s.nudged = e, false
		s.quiz(e)
	case Review:
		if s.topics[e.Topic] == nil {
			return
		}
		s.Last, s.nudged = e, false
		s.review(e)
	case Skip:
		s.skip()
	case Easier, Harder:
		s.nudge(e.Kind)
	}
}

func (s *State) touch(id string) *topic {
	t := s.topics[id]
	if !t.touched {
		t.level, t.hasLevel = s.levelOf(id), true
		t.touched = true
		s.order = append(s.order, id)
	}
	s.lastIn = id
	return t
}

func (s *State) finish(id string, level int) {
	u := s.subs[id]
	u.best, u.open, u.stuck = max(u.best, level), false, false
}

func (s *State) quiz(e *Event) {
	c := s.c.Sub(e.Sub)
	total := len(c.Levels[e.Level].Quizzes[e.Quiz&1])
	all, most := e.Right >= total, 2*e.Right > total
	s.subs[e.Sub].tries[e.Level]++
	detour := s.back != "" && s.back != e.Sub
	t := s.touch(c.Topic.ID)
	s.now = nil
	switch {
	case !all && !e.Second:
		s.now = &try{e.Sub, e.Level, true}
		s.why = "Here’s the same idea explained another way, with new questions."
	case detour:
		// However that went, the student has had a look. Back to where they were.
		if most {
			s.finish(e.Sub, e.Level)
		}
		if s.subs[s.back] == nil {
			s.back = ""
			break
		}
		s.now = &try{s.back, 0, false}
		s.why = fmt.Sprintf("Now back to “%s”, with that fresh in your mind.", s.c.Sub(s.back).Title)
	case all:
		s.finish(e.Sub, e.Level)
		s.back = ""
		t.level = min(e.Level+1, course.TopLevel)
		if e.Level < course.TopLevel {
			s.why = "You got every question right, so this one goes a step further."
		} else {
			s.why = "You got every question right, so you’re staying at exam level."
		}
	case most:
		s.finish(e.Sub, e.Level)
		s.back = ""
		t.level = e.Level
		s.why = "That came together on the second try. Here’s the next idea."
	case e.Level > 0:
		t.level = e.Level - 1
		s.now = &try{e.Sub, e.Level - 1, false}
		s.why = "Here’s a different way in, using simpler cases."
	default:
		t.level = 0
		if s.back == "" {
			if p := s.earlier(c); p != nil {
				s.back = e.Sub
				s.now = &try{p.ID, 0, false}
				s.why = fmt.Sprintf("“%s” builds on this idea, so a quick look here will help.", c.Title)
				return
			}
		}
		s.back = ""
		s.putOff(e.Sub)
		s.subs[e.Sub].stuck = true
		s.why = fmt.Sprintf("We’ll come back to “%s” later. Here’s something new.", c.Title)
	}
}

// putOff leaves a subtopic for after the new ones.
func (s *State) putOff(id string) {
	u := s.subs[id]
	u.later++
	if u.open {
		u.open, u.best = false, -1
	}
}

// earlier finds a subtopic that c builds on.
func (s *State) earlier(c *course.Subtopic) *course.Subtopic {
	for _, id := range c.BuildsOn {
		if p := s.c.Sub(id); p != nil && id != c.ID {
			return p
		}
	}
	return nil
}

func (s *State) review(e *Event) {
	t := s.touch(e.Topic)
	t.reviews++
	n := 0
	for _, id := range e.Wrong {
		if u := s.subs[id]; u != nil {
			u.open = true
			n++
		}
	}
	if e.Level == course.TopLevel {
		t.passed = 5*n <= len(e.Subs)
	}
	s.now, s.back = nil, ""
	switch n {
	case 0:
		s.why = "You remembered all of that topic."
	case 1:
		s.why = "One idea from the review needs another look."
	default:
		s.why = "A few ideas from the review need another look."
	}
}

func (s *State) skip() {
	i := s.Next()
	switch i.Kind {
	case Capsule:
		s.putOff(i.Sub.ID)
		if s.back != "" && s.back != i.Sub.ID && s.subs[s.back] != nil {
			s.putOff(s.back)
		}
	case Review:
		s.topics[i.Topic.ID].reviews++
	}
	s.now, s.back = nil, ""
	s.why = "You skipped that quiz, so it didn’t count. It will come back later."
}

func (s *State) nudge(kind string) {
	i := s.Next()
	if s.nudged || s.Last == nil || i.Kind == Done {
		return
	}
	s.nudged = true
	by, asked := -1, "easier"
	if kind == Harder {
		by, asked = 1, "harder"
	}
	l := min(max(i.Level+by, 0), course.TopLevel)
	if l == i.Level {
		s.why = fmt.Sprintf("You asked for something %s. This is already the %s level.", asked, map[int]string{-1: "easiest", 1: "hardest"}[by])
		return
	}
	t := s.topics[i.Topic.ID]
	t.level, t.hasLevel = l, true
	if i.Kind == Capsule {
		s.now = &try{i.Sub.ID, l, false}
	}
	s.why = fmt.Sprintf("You asked for something %s, so this one is at %s.", asked, lower(course.LevelName(l)))
}

func lower(level string) string {
	if level == "" {
		return level
	}
	return string(level[0]|0x20) + level[1:]
}

// levelOf is the level for the next subtopic in a topic. A new topic starts in
// the middle, unless the last two both went easily or were both hard.
func (s *State) levelOf(id string) int {
	t := s.topics[id]
	if t.hasLevel {
		return t.level
	}
	if n := len(s.order); n >= 2 {
		a, b := s.topics[s.order[n-1]].level, s.topics[s.order[n-2]].level
		if a == b {
			return a
		}
	}
	return course.TopLevel / 2
}

func (s *State) capsule(u *course.Subtopic, level int, second bool) Item {
	return Item{Kind: Capsule, Sub: u, Topic: u.Topic, Level: level, Second: second,
		Quiz: s.subs[u.ID].tries[level] % 2, Why: s.reason(u.Topic)}
}

func (s *State) reviewOf(t *course.Topic, level int) Item {
	i := Item{Kind: Review, Topic: t, Level: level, Quiz: 1, Nth: s.topics[t.ID].reviews,
		Why: "You’ve worked through this topic. Here’s one question on each part."}
	for _, u := range t.Subs {
		if s.subs[u.ID].best >= 0 {
			i.Subs = append(i.Subs, u)
		}
	}
	return i
}

// reason adds the change of topic, which the last quiz couldn't know about.
func (s *State) reason(t *course.Topic) string {
	if s.why == "" && s.lastIn == "" {
		return "This is where the course begins."
	}
	if s.now == nil && s.lastIn != "" && s.lastIn != t.ID && !s.nudged {
		return fmt.Sprintf("You’ve finished “%s” for now. Next stop: %s.", s.c.Topic(s.lastIn).Name, t.Name)
	}
	return s.why
}

// Next is what the student gets now. It stays the same until they do something.
func (s *State) Next() Item {
	if s.now != nil {
		if u := s.c.Sub(s.now.sub); u != nil {
			return s.capsule(u, s.now.level, s.now.second)
		}
	}
	topics := s.c.Topics()
	// First, everything new, topic by topic, each ending with a review.
	for _, t := range topics {
		covered := 0
		for _, u := range t.Subs {
			if p := s.subs[u.ID]; p.open || (p.best < 0 && p.later == 0) {
				return s.capsule(u, s.levelOf(t.ID), false)
			} else if p.best >= 0 {
				covered++
			}
		}
		if covered > 0 && s.topics[t.ID].reviews == 0 {
			return s.reviewOf(t, s.levelOf(t.ID))
		}
	}
	// Then whatever was put off, then anything only done at the easiest level.
	var pick *course.Subtopic
	for _, t := range topics {
		for _, u := range t.Subs {
			if p := s.subs[u.ID]; p.best < 0 && (pick == nil || p.later < s.subs[pick.ID].later) {
				pick = u
			}
		}
	}
	if pick != nil {
		l := s.levelOf(pick.Topic.ID)
		if s.subs[pick.ID].stuck {
			l = 0
		}
		i := s.capsule(pick, l, false)
		i.Why = "We said we’d come back to this one."
		return i
	}
	tries := func(u *course.Subtopic) (n int) {
		for _, k := range s.subs[u.ID].tries {
			n += k
		}
		return n + s.subs[u.ID].later
	}
	for _, t := range topics {
		for _, u := range t.Subs {
			if s.subs[u.ID].best == 0 && (pick == nil || tries(u) < tries(pick)) {
				pick = u
			}
		}
	}
	if pick != nil {
		i := s.capsule(pick, 1, false)
		i.Why = "You know the basics of this one. Here it is at the next level."
		return i
	}
	// Last, a review of each topic at exam level until it goes well.
	var last *course.Topic
	for _, t := range topics {
		if p := s.topics[t.ID]; len(t.Subs) > 0 && !p.passed && (last == nil || p.reviews < s.topics[last.ID].reviews) {
			last = t
		}
	}
	if last != nil {
		i := s.reviewOf(last, course.TopLevel)
		i.Why = "A review at exam level, to see what has stuck."
		return i
	}
	return Item{Kind: Done}
}

// Nudged says whether "too easy" or "too hard" was already used on this quiz.
func (s *State) Nudged() bool { return s.nudged }

// Progress words for a topic.
const (
	New      = "new"
	Learning = "learning"
	Shaky    = "shaky"
	Solid    = "solid"
)

// Standing is a topic's progress and level, for pages.
type Standing struct {
	Word  string
	Level int
}

func (s *State) Progress(t *course.Topic) Standing {
	w, l := s.Topic(t)
	return Standing{w, l}
}

// Topic says how a topic is going, and its level.
func (s *State) Topic(t *course.Topic) (string, int) {
	p := s.topics[t.ID]
	if !p.touched {
		return New, s.levelOf(t.ID)
	}
	solid := p.passed
	for _, u := range t.Subs {
		if q := s.subs[u.ID]; q.stuck || q.open {
			return Shaky, p.level
		} else if q.best < 1 {
			solid = false
		}
	}
	if solid {
		return Solid, p.level
	}
	return Learning, p.level
}

// SubBest is the hardest level finished, or -1.
func (s *State) SubBest(u *course.Subtopic) int { return s.subs[u.ID].best }

// SubAgain says whether a subtopic needs another look.
func (s *State) SubAgain(u *course.Subtopic) bool { return s.subs[u.ID].stuck || s.subs[u.ID].open }

// Finished counts the subtopics done at any level.
func (s *State) Finished() (n int) {
	for _, u := range s.subs {
		if u.best >= 0 {
			n++
		}
	}
	return
}
