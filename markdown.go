package numcheck

import "regexp"

// Step 1, continued: skip numbers that are markup, not claims.
//
// AI answers are often Markdown, and a numbered list's "1." "2." "3." count the list's items; they
// say nothing about the tool result. They are list markers as CommonMark defines them: one to nine
// digits at the start of a line, then "." or ")", then a space or the line's end. A heading or quote
// may come first ("## 2. Returns", "> 1. …"), and so may bold or italic marks ("**1.** …").
//
// They are left out before numbers are read, but after dates (positions.go): "2015. január 7." at
// the start of a line is a Hungarian date, not item 2015.

// listMarkerRe matches a list marker; group 1 is its number and delimiter.
var listMarkerRe = regexp.MustCompile(`(?m)^[ \t]*(?:[>#][>#]*[ \t]*)?(?:[*_]{1,3})?(\d{1,9}[.)])(?:[*_]{1,3})?(?:[ \t]|$)`)

// listMarkers gives the spans of the list markers in text.
func listMarkers(text string) [][2]int {
	var spans [][2]int
	for _, m := range listMarkerRe.FindAllStringSubmatchIndex(text, -1) {
		spans = append(spans, [2]int{m[2], m[3]})
	}
	return spans
}
