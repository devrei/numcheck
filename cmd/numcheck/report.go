package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/devrei/numcheck"
)

// style holds the terminal codes; all empty when colour is off.
type style struct {
	reset, bold, dim, found, derived, near, missing, rule string
}

func newStyle(color bool) style {
	if !color {
		return style{}
	}
	return style{
		reset:   "\x1b[0m",
		bold:    "\x1b[1m",
		dim:     "\x1b[38;5;244m",
		found:   "\x1b[38;5;78m",
		derived: "\x1b[38;5;111m",
		near:    "\x1b[1;38;5;214m",
		missing: "\x1b[1;38;5;203m",
		rule:    "\x1b[38;5;238m",
	}
}

func (s style) of(st numcheck.Status) string {
	switch st {
	case numcheck.Found:
		return s.found
	case numcheck.Derived:
		return s.derived
	case numcheck.Near:
		return s.near
	}
	return s.missing
}

const margin = "  "

// report prints the answer with its numbers coloured, a note for each flagged number, and a summary.
func report(w io.Writer, s style, answerName string, sources []string, answer string, marks []numcheck.Mark, all bool, width int) {
	fmt.Fprintf(w, "\n%s%snumcheck%s  %s%s%s %schecked against%s %s%s%s\n\n",
		margin, s.bold, s.reset, s.bold, answerName, s.reset, s.dim, s.reset, s.bold, strings.Join(sources, ", "), s.reset)

	// Which marks get a note, and their numbers.
	note := map[int]int{}
	var listed []int
	for i, m := range marks {
		if all || m.Status != numcheck.Found {
			listed = append(listed, i)
			note[i] = len(listed)
		}
	}

	for _, line := range wrap(answer, marks, note, width) {
		if len(line) == 0 {
			fmt.Fprintln(w)
			continue
		}
		fmt.Fprintln(w, margin+render(line, s))
	}

	if len(listed) > 0 {
		fmt.Fprintln(w)
		notes(w, s, marks, listed)
	}
	fmt.Fprintln(w)
	summary(w, s, marks, width)
	fmt.Fprintln(w)
}

// cell is one character of the reflowed answer and how to colour it.
type cell struct {
	r      rune
	status numcheck.Status // empty for ordinary text
	marker bool            // a note number
}

// wrap reflows the answer to width, keeping its paragraphs, and gives each character its colour.
// A note number in superscript follows each listed number.
func wrap(answer string, marks []numcheck.Mark, note map[int]int, width int) [][]cell {
	statusAt := func(i int) numcheck.Status {
		for _, m := range marks {
			if i >= m.Start && i < m.End {
				return m.Status
			}
		}
		return ""
	}
	endsAt := map[int]int{} // byte offset just after a number -> its note number
	for i, m := range marks {
		if n, ok := note[i]; ok {
			endsAt[m.End] = n
		}
	}

	var lines [][]cell
	base := 0 // byte offset of the paragraph in the answer
	for _, para := range strings.Split(answer, "\n") {
		start := base
		base += len(para) + 1
		if strings.TrimSpace(para) == "" {
			if len(lines) > 0 && len(lines[len(lines)-1]) > 0 {
				lines = append(lines, nil)
			}
			continue
		}

		var words [][]cell
		var cur []cell
		flush := func() {
			if len(cur) > 0 {
				words = append(words, cur)
				cur = nil
			}
		}
		for i, r := range para {
			// Break at spaces, but not inside a number ("4 p.m.") or at a no-break space ("42 %").
			if unicode.IsSpace(r) && r != '\u00a0' && r != '\u202f' && statusAt(start+i) == "" {
				flush()
				continue
			}
			cur = append(cur, cell{r: r, status: statusAt(start + i)})
			if n, ok := endsAt[start+i+utf8.RuneLen(r)]; ok {
				for _, d := range superscript(n) {
					cur = append(cur, cell{r: d, status: statusAt(start + i), marker: true})
				}
			}
		}
		flush()

		var line []cell
		for _, word := range words {
			if len(line) > 0 && len(line)+1+len(word) > width {
				lines = append(lines, line)
				line = nil
			}
			if len(line) > 0 {
				line = append(line, cell{r: ' '})
			}
			line = append(line, word...)
		}
		lines = append(lines, line)
	}
	if len(lines) > 0 && lines[len(lines)-1] == nil {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func render(line []cell, s style) string {
	var b strings.Builder
	var on numcheck.Status
	for _, c := range line {
		if c.status != on {
			if on != "" {
				b.WriteString(s.reset)
			}
			if c.status != "" {
				b.WriteString(s.of(c.status))
			}
			on = c.status
		}
		b.WriteRune(c.r)
	}
	if on != "" {
		b.WriteString(s.reset)
	}
	return b.String()
}

func superscript(n int) []rune {
	const digits = "⁰¹²³⁴⁵⁶⁷⁸⁹"
	var out []rune
	for _, d := range fmt.Sprint(n) {
		out = append(out, []rune(digits)[d-'0'])
	}
	return out
}

var label = map[numcheck.Status]string{numcheck.Found: "found", numcheck.Derived: "derived", numcheck.Near: "near", numcheck.NotFound: "not found"}

// notes prints one block per listed number:
//
//	¹ 42 %     near       41%   appliance_timing › uses_starting.before 16:00
//	                            0.41 as a percentage
func notes(w io.Writer, s style, marks []numcheck.Mark, listed []int) {
	numW, labW := 0, 0
	for _, i := range listed {
		numW = max(numW, utf8.RuneCountInString(strings.TrimSpace(marks[i].Text)))
		labW = max(labW, len(label[marks[i].Status]))
	}
	for k, i := range listed {
		m := marks[i]
		text := strings.TrimSpace(m.Text)
		sup := string(superscript(k + 1))
		lead := fmt.Sprintf("%s%s%-3s%s%s%s%s  %s%s%s  ",
			margin, s.of(m.Status), sup, s.reset,
			s.bold, text, strings.Repeat(" ", numW-utf8.RuneCountInString(text)), s.of(m.Status), pad(label[m.Status], labW), s.reset)
		indent := margin + strings.Repeat(" ", 3+numW+2+labW+2)

		if m.Match == nil {
			fmt.Fprintf(w, "%s%snothing to compare it with%s\n", lead, s.dim, s.reset)
			continue
		}
		readAs := ""
		if m.Ambiguous && m.Other != nil {
			readAs = fmt.Sprintf("%sread as %s; could also be %s%s", s.dim, num(m.Value), num(m.Other.Value), s.reset)
		}
		if m.Status == numcheck.Derived {
			with := m.Match.With.Path
			if m.Match.With.Source != m.Match.Source {
				with = m.Match.With.Source + s.dim + " › " + s.reset + with
			}
			fmt.Fprintf(w, "%s%s %s= %s%s\n", lead, m.Match.How, s.dim, s.reset, closest(m))
			fmt.Fprintf(w, "%s%s%s › %s%s %s%s %s\n", indent, m.Match.Source, s.dim, s.reset, m.Match.Path, s.dim+m.Match.Op, s.reset, with)
			if readAs != "" {
				fmt.Fprintln(w, indent+readAs)
			}
			continue
		}
		var value string
		switch {
		case m.Status == numcheck.Found:
			value = ""
		case m.Kind == numcheck.Date:
			value = m.Match.Text + "  "
		default:
			value = closest(m) + "  "
		}
		if m.Status == numcheck.NotFound {
			value = s.dim + "closest " + s.reset + value
		}
		where := m.Match.Source
		if m.Match.Path != "" {
			where += s.dim + " › " + s.reset + m.Match.Path
		}
		fmt.Fprintf(w, "%s%s%s\n", lead, value, where)
		if m.Match.How != "" {
			fmt.Fprintf(w, "%s%s%s%s\n", indent, s.dim, how(m), s.reset)
		}
		if readAs != "" {
			fmt.Fprintln(w, indent+readAs)
		}
	}
}

// closest is the source value written the way the answer writes its number.
func closest(m numcheck.Mark) string {
	e := m.Explain()
	for _, word := range []string{" near ", " closest ", " = "} {
		if i := strings.Index(e, word); i >= 0 {
			rest := e[i+len(word):]
			if j := strings.Index(rest, " ("); j >= 0 {
				return rest[:j]
			}
		}
	}
	return ""
}

// how is the conversion, with the value as the source has it: "0.41 as a percentage".
func how(m numcheck.Mark) string {
	e := m.Explain()
	if i := strings.LastIndex(e, ", "); i >= 0 && strings.HasSuffix(e, m.Match.How+")") {
		return strings.TrimSuffix(e[i+2:], ")")
	}
	return m.Match.How
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func pad(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-len(s)))
}

// summary prints a bar split by status and the counts under it.
func summary(w io.Writer, s style, marks []numcheck.Mark, width int) {
	count := map[numcheck.Status]int{}
	for _, m := range marks {
		count[m.Status]++
	}
	total := len(marks)
	if total == 0 {
		fmt.Fprintf(w, "%s%sno numbers in the answer%s\n", margin, s.dim, s.reset)
		return
	}
	order := []numcheck.Status{numcheck.Found, numcheck.Derived, numcheck.Near, numcheck.NotFound}

	// Each status gets its share of the bar, and at least one block when it has any.
	cells := map[numcheck.Status]int{}
	used := 0
	for _, st := range order {
		if count[st] > 0 {
			cells[st] = max(1, count[st]*width/total)
			used += cells[st]
		}
	}
	cells[numcheck.Found] += width - used
	var bar strings.Builder
	for _, st := range order {
		if cells[st] > 0 {
			bar.WriteString(s.of(st) + strings.Repeat("━", cells[st]) + s.reset)
		}
	}
	fmt.Fprintln(w, margin+bar.String())

	plural := ""
	if total != 1 {
		plural = "s"
	}
	parts := []string{fmt.Sprintf("%s%d number%s%s", s.bold, total, plural, s.reset)}
	for _, st := range order {
		c := s.of(st)
		if count[st] == 0 {
			c = s.dim
		}
		parts = append(parts, fmt.Sprintf("%s● %d %s%s", c, count[st], label[st], s.reset))
	}
	fmt.Fprintln(w, margin+strings.Join(parts, "   "))
}
