// Command taubench checks every assistant reply in τ-bench's recorded conversations with numcheck
// and counts the marks, per file. τ-bench (github.com/sierra-research/tau-bench, MIT licence) records
// GPT-4o and Claude 3.5 Sonnet serving airline and retail customers with tools; its
// historical_trajectories folder holds the conversations:
//
//	git clone --depth 1 https://github.com/sierra-research/tau-bench
//	go run ./bench/taubench tau-bench/historical_trajectories/*.json
//
// The sources for a reply are what the model had seen by then: the policy (its system prompt), every
// earlier tool result and every earlier user message. A reply's tool call, if any, is cut off; only
// its prose is checked. -marks writes every mark as a line of JSON, with its reply, for a closer look.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/devrei/numcheck"
)

type message struct {
	Role    string  `json:"role"`
	Content *string `json:"content"`
	Name    string  `json:"name"`
}

type conversation struct {
	TaskID int       `json:"task_id"`
	Trial  int       `json:"trial"`
	Traj   []message `json:"traj"`
}

type markLine struct {
	File  string        `json:"file"`
	Task  int           `json:"task"`
	Trial int           `json:"trial"`
	Turn  int           `json:"turn"`
	Reply string        `json:"reply"`
	Mark  numcheck.Mark `json:"mark"`
}

var statuses = []numcheck.Status{numcheck.Found, numcheck.Weak, numcheck.Derived, numcheck.Near, numcheck.NotFound, numcheck.Miscalculated}

func main() {
	marksTo := flag.String("marks", "", "write every mark, with its reply, as JSON lines to this file")
	flag.Parse()
	var enc *json.Encoder
	if *marksTo != "" {
		f, err := os.Create(*marksTo)
		if err != nil {
			fail(err)
		}
		defer f.Close()
		enc = json.NewEncoder(f)
	}

	fmt.Printf("%-24s %8s", "", "replies")
	for _, s := range statuses {
		fmt.Printf(" %13s", s)
	}
	fmt.Println()
	var replies int
	var spent time.Duration
	for _, path := range flag.Args() {
		b, err := os.ReadFile(path)
		if err != nil {
			fail(err)
		}
		var convs []conversation
		if err := json.Unmarshal(b, &convs); err != nil {
			fail(fmt.Errorf("%s: %w", path, err))
		}
		file := strings.TrimSuffix(filepath.Base(path), ".json")
		count := map[numcheck.Status]int{}
		n := 0
		for _, c := range convs {
			var sources []numcheck.Source
			for i, m := range c.Traj {
				text := ""
				if m.Content != nil {
					text = *m.Content
				}
				switch m.Role {
				case "system":
					sources = append(sources, numcheck.Source{Name: "policy", Text: text})
				case "user":
					sources = append(sources, numcheck.Source{Name: fmt.Sprintf("user %d", i), Text: text})
				case "tool":
					name := fmt.Sprintf("tool %d %s", i, m.Name)
					var data any
					if json.Unmarshal([]byte(text), &data) == nil {
						sources = append(sources, numcheck.Source{Name: name, Data: data})
					} else {
						sources = append(sources, numcheck.Source{Name: name, Text: text})
					}
				case "assistant":
					text = prose(text)
					if strings.TrimSpace(text) == "" {
						continue
					}
					n++
					t := time.Now()
					marks := numcheck.Check(text, sources)
					spent += time.Since(t)
					for _, mk := range marks {
						count[mk.Status]++
						if enc != nil {
							enc.Encode(markLine{file, c.TaskID, c.Trial, i, text, mk})
						}
					}
				}
			}
		}
		replies += n
		fmt.Printf("%-24s %8d", file, n)
		for _, s := range statuses {
			fmt.Printf(" %13d", count[s])
		}
		fmt.Println()
	}
	fmt.Fprintf(os.Stderr, "%d replies, %v a reply\n", replies, spent/time.Duration(max(replies, 1)))
}

// prose is a reply without the tool call some models write after it, in tags like
// <function_calls> whose prefix varies.
func prose(text string) string {
	k := strings.Index(text, "function_calls>")
	if k < 0 {
		return text
	}
	if open := strings.LastIndex(text[:k], "<"); open >= 0 {
		return text[:open]
	}
	return text[:k]
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "taubench:", err)
	os.Exit(2)
}
