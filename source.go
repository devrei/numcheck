package numcheck

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// Source is one tool result the model was given: decoded JSON in Data, or plain text in Text.
type Source struct {
	Name string `json:"name"`
	Data any    `json:"data,omitempty"`
	Text string `json:"text,omitempty"`
}

// Value is one number in a source.
type Value struct {
	Source string  `json:"source"`
	Path   string  `json:"path"` // where it sits in the JSON: "shares.before", "days[3]"; empty for text
	Value  float64 `json:"value"`
	Kind   Kind    `json:"kind"`           // Plain for JSON numbers; as written for numbers in text
	Unit   string  `json:"unit,omitempty"` // for numbers in text
	Text   string  `json:"text,omitempty"` // as written, for numbers in text and for dates
}

// Values lists the numbers in a source, in document order (object keys sorted).
// Numbers inside JSON strings ("33p/kWh", "2015-01-07") count too.
func (s Source) Values() []Value {
	var out []Value
	if s.Text != "" {
		out = s.fromText(out, "", s.Text)
	}
	if s.Data != nil {
		out = s.walk(out, "", s.Data)
	}
	return out
}

func (s Source) walk(out []Value, path string, v any) []Value {
	switch v := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			p := k
			if path != "" {
				p = path + "." + k
			}
			out = s.walk(out, p, v[k])
		}
	case []any:
		for i, e := range v {
			out = s.walk(out, path+"["+strconv.Itoa(i)+"]", e)
		}
	case float64:
		out = append(out, Value{Source: s.Name, Path: path, Value: v, Kind: Plain})
	case json.Number:
		if f, err := v.Float64(); err == nil {
			out = append(out, Value{Source: s.Name, Path: path, Value: f, Kind: Plain})
		}
	case int:
		out = append(out, Value{Source: s.Name, Path: path, Value: float64(v), Kind: Plain})
	case string:
		out = s.fromText(out, path, v)
	}
	return out
}

func (s Source) fromText(out []Value, path, text string) []Value {
	for _, n := range Extract(text) {
		out = append(out, Value{Source: s.Name, Path: path, Value: n.Value, Kind: n.Kind, Unit: n.Unit, Text: strings.TrimSpace(n.Text)})
	}
	return out
}
