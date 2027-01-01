package content

import (
	"strings"
	"testing"
)

var rules = Rules{Questions: 1, Options: 2, MinWords: 1, MaxWords: 9, MinSecond: 1, MaxSecond: 9, NotOnExam: []string{"banned"}}

func sample() string {
	b := "# 1.1.1 Title\n\nStatus: draft\nBuilds on: none\n"
	for _, l := range Levels {
		b += "\n## " + l + "\n\n### Explanation\n\nWords.\n\n### Another way\n\nWords.\n"
		for _, q := range []string{"A", "B"} {
			b += "\n### Quiz " + q + "\n\n**1. Ask " + l + q + "?**\n\n- [x] Yes<br>*Why.*\n- [ ] No<br>*Why not.*\n"
		}
	}
	return b + "\n## Sources\n\n- Book: https://example.com\n"
}

func TestGood(t *testing.T) {
	s, err := Parse(sample())
	if err != nil {
		t.Fatal(err)
	}
	if p := s.Check(rules); len(p) > 0 {
		t.Fatal(p)
	}
}

func TestProblemsAreFound(t *testing.T) {
	for name, c := range map[string]struct{ old, new, want string }{
		"two right":     {"- [ ] No", "- [x] No", "2 right"},
		"no right":      {"- [x] Yes", "- [ ] Yes", "0 right"},
		"same answer":   {"] No<", "] Yes<", "same answer"},
		"banned word":   {"Ask Basics", "Ask banned ", "banned"},
		"no source":     {"- Book: https://example.com", "", "no sources"},
		"level gone":    {"## Standard", "## Other", "needs \"Standard\""},
		"no explaining": {"### Another way\n\nWords.", "### Another way\n", "second explanation"},
	} {
		s, err := Parse(strings.Replace(sample(), c.old, c.new, 1))
		if err != nil {
			t.Fatal(name, err)
		}
		if got := strings.Join(s.Check(rules), "\n"); !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
	if _, err := Parse(strings.Replace(sample(), "<br>*Why.*", "", 1)); err == nil {
		t.Error("an answer with no reason was accepted")
	}
}
