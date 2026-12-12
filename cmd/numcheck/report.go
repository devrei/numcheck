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
	reset, bold, dim, found, weak, derived, near, missing, wrong, rule string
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
		weak:    "\x1b[38;5;250m",
		derived: "\x1b[38;5;111m",
		near:    "\x1b[1;38;5;214m",
		missing: "\x1b[1;38;5;203m",
		wrong:   "\x1b[1;38;5;170m",
		rule:    "\x1b[38;5;238m",
	}
}

func (s style) of(st numcheck.Status) string {
	switch st {
	case numcheck.Found:
		return s.found
	case numcheck.Weak:
		return s.weak
	case numcheck.Derived:
		return s.derived
	case numcheck.Near:
		return s.near
	case numcheck.Miscalculated:
		return s.wrong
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
		// Found and weak numbers trace to the tool; only -all gives them notes.
		if all || (m.Status != numcheck.Found && m.Status != numcheck.Weak) {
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

		// Split the paragraph into words a line may break between. Korean, Chinese and Japanese
		// text may break between any two wide characters, with no space added (word.glued).
		var words []word
		var cur word
		spaced := false // a space came before the word being read
		flush := func() {
			if len(cur.cells) > 0 {
				words = append(words, cur)
			}
			cur = word{}
		}
		for i, r := range para {
			// Break at spaces, but not inside a number ("4 p.m.") or at a no-break space ("42 %").
			if unicode.IsSpace(r) && r != '\u00a0' && r != '\u202f' && statusAt(start+i) == "" {
				flush()
				spaced = true
				continue
			}
			breakable := isWide(r) && statusAt(start+i) == ""
			if breakable {
				flush()
			}
			if len(cur.cells) == 0 {
				cur.glued, spaced = !spaced, false
			}
			cur.cells = append(cur.cells, cell{r: r, status: statusAt(start + i)})
			if n, ok := endsAt[start+i+utf8.RuneLen(r)]; ok {
				for _, d := range superscript(n) {
					cur.cells = append(cur.cells, cell{r: d, status: statusAt(start + i), marker: true})
				}
			}
			if breakable {
				flush()
			}
		}
		flush()

		var line []cell
		lineW := 0
		for _, w := range words {
			gap := 1
			if w.glued {
				gap = 0
			}
			if len(line) > 0 && lineW+gap+cellsWidth(w.cells) > width {
				lines = append(lines, line)
				line, lineW, gap = nil, 0, 0
			}
			if len(line) > 0 && gap == 1 {
				line = append(line, cell{r: ' '})
				lineW++
			}
			line = append(line, w.cells...)
			lineW += cellsWidth(w.cells)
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

var label = map[numcheck.Status]string{numcheck.Found: "found", numcheck.Weak: "weak", numcheck.Derived: "derived", numcheck.Near: "near", numcheck.NotFound: "not found", numcheck.Miscalculated: "miscalculated"}

// notes prints one block per listed number:
//
//	¹ 42 %     near       41%   appliance_timing › uses_starting.before 16:00
//	                            0.41 as a percentage
func notes(w io.Writer, s style, marks []numcheck.Mark, listed []int) {
	numW, labW := 0, 0
	for _, i := range listed {
		numW = max(numW, textWidth(strings.TrimSpace(marks[i].Text)))
		labW = max(labW, len(label[marks[i].Status]))
	}
	for k, i := range listed {
		m := marks[i]
		text := strings.TrimSpace(m.Text)
		sup := string(superscript(k + 1))
		lead := fmt.Sprintf("%s%s%-3s%s%s%s%s  %s%s%s  ",
			margin, s.of(m.Status), sup, s.reset,
			s.bold, text, strings.Repeat(" ", numW-textWidth(text)), s.of(m.Status), pad(label[m.Status], labW), s.reset)
		indent := margin + strings.Repeat(" ", 3+numW+2+labW+2)

		if eq := m.Equation; eq != nil && (m.Status == numcheck.Miscalculated || m.Status == numcheck.Derived) {
			if m.Status == numcheck.Miscalculated {
				fmt.Fprintf(w, "%s%s %sis%s %s\n", lead, eq.Working, s.dim, s.reset, m.Gives())
				fmt.Fprintf(w, "%s%sthe answer works it out wrongly%s\n", indent, s.dim, s.reset)
				continue
			}
			fmt.Fprintf(w, "%s%s %s= %s%s\n", lead, eq.Working, s.dim, s.reset, text)
			fmt.Fprintf(w, "%s%sworked out in the answer%s\n", indent, s.dim, s.reset)
			confidence(w, s, m, indent)
			continue
		}
		if m.Match == nil {
			fmt.Fprintf(w, "%s%snothing to compare it with%s\n", lead, s.dim, s.reset)
			continue
		}
		readAs := ""
		if m.Ambiguous && m.Other != nil {
			used, other := num(m.Value), num(m.Other.Value)
			if m.Kind == numcheck.Date {
				used, other = m.ISO, m.Other.ISO // 07/01/2015: 2015-01-07 or 2015-07-01
			}
			readAs = fmt.Sprintf("%sread as %s; could also be %s%s", s.dim, used, other, s.reset)
		}
		if m.Status == numcheck.Derived {
			paths := m.Match.Path
			for _, v := range append([]numcheck.Value{*m.Match.With}, m.Match.More...) {
				with := v.Path
				if v.Source != m.Match.Source {
					with = v.Source + s.dim + " › " + s.reset + with
				}
				paths += fmt.Sprintf(" %s%s%s %s", s.dim, m.Match.Op, s.reset, with)
			}
			fmt.Fprintf(w, "%s%s %s= %s%s\n", lead, m.Match.Working, s.dim, s.reset, m.Shown())
			fmt.Fprintf(w, "%s%s%s › %s%s\n", indent, m.Match.Source, s.dim, s.reset, paths)
			if readAs != "" {
				fmt.Fprintln(w, indent+readAs)
			}
			confidence(w, s, m, indent)
			continue
		}
		var value string
		switch {
		case m.Status == numcheck.Weak:
			why := string(m.WeakBecause)
			if m.WeakBecause == numcheck.SeveralPlaces {
				why = fmt.Sprintf("given by %d values", m.Places)
			}
			value = s.dim + why + s.reset + "  "
		case m.Status == numcheck.Found:
			value = ""
		default:
			value = m.Shown() + "  "
		}
		if m.Status == numcheck.NotFound {
			value = s.dim + "closest " + s.reset + value
		}
		where := m.Match.Source
		if m.Match.Path != "" {
			where += s.dim + " › " + s.reset + m.Match.Path
		}
		fmt.Fprintf(w, "%s%s%s\n", lead, value, where)
		if r := m.Match.Rewritten(); r != "" {
			fmt.Fprintf(w, "%s%s%s%s\n", indent, s.dim, r, s.reset)
		}
		if readAs != "" {
			fmt.Fprintln(w, indent+readAs)
		}
		confidence(w, s, m, indent)
	}
}

// confidence prints how much a traced number proves, when that is less than high:
//
//	medium confidence: few digits shown
func confidence(w io.Writer, s style, m numcheck.Mark, indent string) {
	if m.Confidence == "" || m.Confidence == numcheck.High {
		return
	}
	var why []string
	for _, d := range m.Doubts {
		if m.Status == numcheck.Weak && string(d) == string(m.WeakBecause) {
			continue // the note already says it
		}
		why = append(why, string(d))
	}
	line := string(m.Confidence) + " confidence"
	if len(why) > 0 {
		line += ": " + strings.Join(why, "; ")
	}
	fmt.Fprintf(w, "%s%s%s%s\n", indent, s.dim, line, s.reset)
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// word is a run of cells a line may not break inside. glued means no space comes before it.
type word struct {
	cells []cell
	glued bool
}

// isWide reports whether r takes two columns in a terminal: Han, Kana, Hangul, and full-width forms
// and CJK punctuation ("、", "。", "％"). A rough East Asian Width, enough for answers in these scripts.
func isWide(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) ||
		(r >= 0x3000 && r <= 0x303f) || (r >= 0xff01 && r <= 0xff60) || (r >= 0xffe0 && r <= 0xffe6)
}

// textWidth is how many terminal columns s takes.
func textWidth(s string) int {
	w := 0
	for _, r := range s {
		w++
		if isWide(r) {
			w++
		}
	}
	return w
}

func cellsWidth(cs []cell) int {
	w := 0
	for _, c := range cs {
		w++
		if isWide(c.r) {
			w++
		}
	}
	return w
}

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
	order := []numcheck.Status{numcheck.Found, numcheck.Weak, numcheck.Derived, numcheck.Near, numcheck.NotFound, numcheck.Miscalculated}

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
		// Zero counts are left out, except found and not found: "0 not found" is the good news.
		if count[st] == 0 && st != numcheck.Found && st != numcheck.NotFound {
			continue
		}
		c := s.of(st)
		if count[st] == 0 {
			c = s.dim
		}
		parts = append(parts, fmt.Sprintf("%s● %d %s%s", c, count[st], label[st], s.reset))
	}
	fmt.Fprintln(w, margin+strings.Join(parts, "   "))
}
