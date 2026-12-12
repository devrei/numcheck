package numcheck

// Part of step 5: counts. "2 passengers" is seldom a value in the tool result: it is how many
// entries a list there has, `"passengers": [{…}, {…}]`. So each list and object in a source gives
// its size as a value with Role Count. A size matches only a whole number that the answer follows
// with the list's name, singular or plural ("1 passenger", "2 passengers"); a bare "2" never does,
// so sizes add no chance matches. The name is the whole key: "2 passengers" doesn't name
// "saved_passengers", the people a user may book for, but "2 saved passengers" does. It must be
// the word the key uses: "2 pasahero" doesn't name "passengers".

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	// Count is the Role of a value that is the size of a list or object in the tool result.
	Count Role = "count"
	// Counted is how a count was compared: "2 as the number of entries".
	Counted Conversion = "as the number of entries"
)

// nounRe reads up to two words after a number: "passengers" in "2 passengers", "checked bags".
var nounRe = regexp.MustCompile(`^[ \x{00A0}]+(\pL+)(?:[ \x{00A0}]+(\pL+))?`)

// withNouns records the words after each plain whole number, for counts.
func withNouns(text string, ns []Number) {
	for i := range ns {
		n := &ns[i]
		if n.Kind != Plain || n.Unit != "" || n.Decimals != 0 || n.Value < 0 {
			continue
		}
		if m := nounRe.FindStringSubmatch(text[n.End:]); m != nil {
			n.nouns = [2]string{strings.ToLower(m[1]), strings.ToLower(m[2])}
		}
	}
}

// counts lists the size of every list and object in a source below its top level.
func (s Source) counts() []Value {
	var out []Value
	var walk func(path string, v any)
	walk = func(path string, v any) {
		add := func(size int) {
			if path != "" && size > 0 {
				out = append(out, Value{Source: s.Name, Path: path, Value: float64(size), Kind: Plain, Role: Count})
			}
		}
		switch v := v.(type) {
		case map[string]any:
			add(len(v))
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			slices.Sort(keys) // in a fixed order, as Values gives them
			for _, k := range keys {
				p := k
				if path != "" {
					p = path + "." + k
				}
				walk(p, v[k])
			}
		case []any:
			add(len(v))
			for i, e := range v {
				walk(path+"["+strconv.Itoa(i)+"]", e)
			}
		}
	}
	walk("", s.Data)
	return out
}

// listName is the words of the key a list's path ends with, lower case: "saved", "passengers" for
// "user.saved_passengers". An entry of a list, "passengers[0]", has no name of its own: nil for it.
func listName(path string) []string {
	last := path[strings.LastIndex(path, ".")+1:]
	if strings.HasSuffix(last, "]") {
		return nil
	}
	words := keyWords(last)
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}
	return words
}

// names reports whether the words after a number name a list: its one word, either of them
// ("2 checked passengers"), or its two words in order ("2 saved passengers").
func names(nouns [2]string, name []string) bool {
	switch len(name) {
	case 1:
		return sameNoun(nouns[0], name[0]) || sameNoun(nouns[1], name[0])
	case 2:
		return nouns[0] == name[0] && sameNoun(nouns[1], name[1])
	}
	return false
}

// sameNoun reports whether two lower-case words are one noun, singular or plural: "passenger" and
// "passengers", "address" and "addresses", "entry" and "entries".
func sameNoun(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	return a == b || b == a+"s" || b == a+"es" ||
		(strings.HasSuffix(a, "y") && b == a[:len(a)-1]+"ies")
}

// markCounts marks numbers that name a list's size, where nothing gave them or gave them only weakly.
func markCounts(marks []Mark, counts []Value) []Mark {
	for i, m := range marks {
		if (m.Status != NotFound && m.Status != Near && m.Status != Weak) || m.nouns[0] == "" || m.Role != Quantity || m.Other != nil || m.Value != math.Trunc(m.Value) {
			continue
		}
		for _, c := range counts {
			if c.Value == m.Value && names(m.nouns, listName(c.Path)) {
				marks[i] = Mark{Number: m.Number, Status: Found, Match: &Match{Value: c, As: c.Value, How: Counted}}
				break
			}
		}
	}
	return marks
}
