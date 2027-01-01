// Command checkcontent checks a course's capsules and reports what is still
// missing. Run it from the project root:
//
//	go run ./cmd/checkcontent            problems and progress
//	go run ./cmd/checkcontent -complete  also fails if anything is missing
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"learningcapsules/internal/content"
)

func main() {
	dir := flag.String("dir", "content/ap-psychology", "course folder")
	outline := flag.String("outline", "docs/ap-psychology-outline.md", "course outline")
	complete := flag.Bool("complete", false, "fail if any subtopic is missing")
	flag.Parse()

	excluded, err := os.ReadFile(filepath.Join(*dir, "not-on-exam.txt"))
	check(err)
	rules := content.Rules{Questions: 3, Options: 4, MinWords: 180, MaxWords: 450, MinSecond: 60, MaxSecond: 200,
		NotOnExam: strings.FieldsFunc(string(excluded), func(r rune) bool { return r == '\n' })}

	plan, err := os.ReadFile(*outline)
	check(err)
	titles := map[string]string{}
	var order []string
	for _, m := range regexp.MustCompile(`(?m)^\| (\d+\.\d+\.\d+) \| (.+?) \|`).FindAllStringSubmatch(string(plan), -1) {
		titles[m[1]] = m[2]
		order = append(order, m[1])
	}

	files, err := filepath.Glob(filepath.Join(*dir, "unit-*", "*.md"))
	check(err)
	sort.Strings(files)
	var problems []string
	done := map[string]bool{}
	questions, longest, places := 0, 0, [4]int{}
	for _, f := range files {
		s, err := content.Load(f)
		if err != nil {
			problems = append(problems, f+": "+err.Error())
			continue
		}
		problems = append(problems, s.Check(rules)...)
		if titles[s.ID] != s.Title {
			problems = append(problems, fmt.Sprintf("%s: title %q isn't the one in the outline", s.ID, s.Title))
		}
		if s.BuildsOn != "none" {
			for _, b := range strings.Split(s.BuildsOn, ", ") {
				if titles[b] == "" {
					problems = append(problems, s.ID+": builds on "+b+", which isn't in the outline")
				}
			}
		}
		done[s.ID] = true
		for _, c := range s.Capsules {
			for _, quiz := range c.Quizzes {
				for _, q := range quiz {
					questions++
					best, right := 0, 0
					for i, o := range q.Options {
						if o.Right {
							right = len(o.Text)
							if i < 4 {
								places[i]++
							}
						} else {
							best = max(best, len(o.Text))
						}
					}
					if right > best {
						longest++
					}
				}
			}
		}
	}
	missing := 0
	for _, id := range order {
		if !done[id] {
			missing++
		}
	}
	for _, p := range problems {
		fmt.Println("PROBLEM", p)
	}
	fmt.Printf("%d of %d subtopics written, %d capsules, %d questions, %d problems\n", len(order)-missing, len(order), 3*len(done), questions, len(problems))
	if questions > 0 {
		fmt.Printf("Right answer is first, second, third, fourth: %v. It is the longest in %d%% of questions\n", places, 100*longest/questions)
	}
	if len(problems) > 0 || (*complete && missing > 0) {
		os.Exit(1)
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
