package numcheck

// Step 1, continued: read positions, the numbers that mark a point on a scale everyone agreed on.
//
// A date or a time of day says where, not how much: 14:30 can be close to 14:35, but it can't be
// added to anything or multiplied. Such numbers get Role Position, and their ISO 8601 form in ISO
// ("2015-01-07", "16:00", "14:30:15"), whatever way they are written. Step 4 compares positions by
// that form: dates must be the same date, times the same minute (or second, when the answer shows
// seconds), or within TimeTolerance to be near (match.go).
//
// The ISO 8601 forms read here, as tool results write them:
//   - a calendar date: 2015-01-07
//   - a date and time: 2015-01-07T16:00, 2015-01-07 16:00:30, with fractions of a second and an
//     offset ("Z", "+09:00") allowed. They give two positions, the date and the time of day, since
//     an answer says them apart ("on 7 January at 4 p.m."). The offset is kept in Text but not
//     applied: times are compared as written.
//   - a time with seconds: 14:30:15, 9:05:30
// Times written other ways ("16:00", "4 p.m.", "16時") are read in extract.go and get their ISO
// form here.

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
)

// Position marks a point on a scale: a date or a time of day. See Role.
const Position Role = "position"

var (
	// isoDateTimeRe: groups 1-3 the date (ending at m[7]); 4 the time (hour 5 starting at m[10],
	// minute 6, second 7), 8 the offset.
	isoDateTimeRe = regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})` +
		`(?:[T ]((\d{2}):(\d{2})(?::(\d{2})(?:[.,]\d+)?)?)(Z|[+-]\d{2}(?::?\d{2})?)?)?`)
	secondsRe = regexp.MustCompile(`(\d{1,2}):(\d{2}):(\d{2})`)
)

// isoPositions reads the ISO 8601 dates, date-times and times with seconds in text (digits already
// 0-9), and the dates written in words (dates.go). taken lists the spans they cover, valid or not, so no other number is read inside them.
func isoPositions(text string) (ns []Number, taken [][2]int) {
	for _, m := range isoDateTimeRe.FindAllStringSubmatchIndex(text, -1) {
		start, end := m[0], m[1]
		if m[8] >= 0 && !boundary(text, start, end) && boundary(text, start, m[7]) {
			end, m[8] = m[7], -1 // "2015-01-07 16:00x" is not a date-time; read the date alone
		}
		taken = append(taken, [2]int{start, end})
		if !boundary(text, start, end) {
			continue
		}
		y, mo, d := atoi(text, m, 1), atoi(text, m, 2), atoi(text, m, 3)
		if mo < 1 || mo > 12 || d < 1 || d > 31 {
			continue
		}
		dateEnd := m[7]
		ns = append(ns, Number{Text: text[start:dateEnd], Start: start, End: dateEnd, Kind: Date, Role: Position,
			ISO: fmt.Sprintf("%04d-%02d-%02d", y, mo, d)})
		if m[8] >= 0 {
			if t, ok := clockAt(text, m[10], end, atoi(text, m, 5), atoi(text, m, 6), m[14] >= 0, atoi(text, m, 7)); ok {
				ns = append(ns, t)
			}
		}
	}
	dates, spans := wordDates(text, taken) // "7 January 2015", "2015年1月7日" (dates.go)
	ns, taken = append(ns, dates...), append(taken, spans...)
	for _, m := range secondsRe.FindAllStringSubmatchIndex(text, -1) {
		if inside(taken, m[0]) {
			continue
		}
		taken = append(taken, [2]int{m[0], m[1]})
		if !boundary(text, m[0], m[1]) {
			continue
		}
		if t, ok := clockAt(text, m[0], m[1], atoi(text, m, 1), atoi(text, m, 2), true, atoi(text, m, 3)); ok {
			ns = append(ns, t)
		}
	}
	return ns, taken
}

// clockAt is the time of day text[start:end], or false when the hour, minute or second is out of range.
func clockAt(text string, start, end, h, min int, withSeconds bool, s int) (Number, bool) {
	if h > 24 || min > 59 || s > 60 || h == 24 && (min > 0 || s > 0) {
		return Number{}, false
	}
	n := Number{Text: text[start:end], Start: start, End: end, Kind: Time, Role: Position,
		Value: float64(h) + float64(min)/60 + float64(s)/3600}
	n.ISO = fmt.Sprintf("%02d:%02d", h, min)
	if withSeconds {
		n.ISO += fmt.Sprintf(":%02d", s)
	}
	return n, true
}

// inside reports whether i falls within one of the spans.
func inside(spans [][2]int, i int) bool {
	for _, s := range spans {
		if i >= s[0] && i < s[1] {
			return true
		}
	}
	return false
}

// atoi reads submatch g of m as a whole number; 0 when it didn't match.
func atoi(text string, m []int, g int) int {
	if m[2*g] < 0 {
		return 0
	}
	v, _ := strconv.Atoi(text[m[2*g]:m[2*g+1]])
	return v
}

// withPositions gives every date and time of day Role Position and, when it has none yet, its
// ISO 8601 form: "4 p.m." is 16:00, "16時30分" 16:30.
func withPositions(ns []Number) {
	for i := range ns {
		n := &ns[i]
		if n.Kind != Time && n.Kind != Date {
			continue
		}
		n.Role = Position
		if n.ISO == "" && n.Kind == Time {
			minutes := int(math.Round(n.Value * 60))
			n.ISO = fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
		}
	}
}
