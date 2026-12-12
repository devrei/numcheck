package numcheck

// Step 3: list the numbers in each tool result, and read units from JSON key names.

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
	Kind   Kind    `json:"kind"`           // from the key name for JSON numbers (see hint); as written for numbers in text
	Unit   string  `json:"unit,omitempty"` // "p", "£", "kWh", ...; empty when nothing says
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
		out = s.walk(out, "", hint{}, s.Data)
	}
	return out
}

// hint is what a JSON key says about the numbers under it: "price_p" holds pence, "cost_gbp" pounds,
// "wh_by_hour" watt-hours, "share_of_uses" fractions. A key without a hint passes its parent's on.
type hint struct {
	kind Kind
	unit string
}

var keyHints = map[string]hint{
	"p": {Money, "p"}, "pence": {Money, "p"},
	"pounds": {Money, "£"}, "euros": {Money, "€"}, "dollars": {Money, "$"}, "pesos": {Money, "₱"},
	"won": {Money, "₩"}, "yen": {Money, "¥"}, "yuan": {Money, "CN¥"}, "rmb": {Money, "CN¥"},
	"rupees": {Money, "₹"}, "reais": {Money, "R$"}, "lira": {Money, "₺"},
	"pct": {Percent, ""}, "percent": {Percent, ""}, "percentage": {Percent, ""},
	"share": {Share, ""}, "shares": {Share, ""}, "ratio": {Share, ""}, "fraction": {Share, ""}, "proportion": {Share, ""},
	"kwh": {Plain, "kWh"}, "wh": {Plain, "Wh"}, "kw": {Plain, "kW"}, "w": {Plain, "W"}, "watts": {Plain, "W"},
}

func init() {
	// Currency codes as key words: "price_eur", "cost_krw" (currency.go). "try" (Turkish lira) is
	// left out: in a key it is far more often the English word.
	for code, unit := range currencyCodes {
		if code != "TRY" {
			keyHints[strings.ToLower(code)] = hint{Money, unit}
		}
	}
}

func keyHint(key string, parent hint) hint {
	for _, tok := range strings.FieldsFunc(strings.ToLower(key), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if h, ok := keyHints[tok]; ok {
			return h
		}
	}
	return parent
}

func (s Source) walk(out []Value, path string, h hint, v any) []Value {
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
			out = s.walk(out, p, keyHint(k, h), v[k])
		}
	case []any:
		for i, e := range v {
			out = s.walk(out, path+"["+strconv.Itoa(i)+"]", h, e)
		}
	case float64:
		out = append(out, s.number(path, h, v))
	case json.Number:
		if f, err := v.Float64(); err == nil {
			out = append(out, s.number(path, h, f))
		}
	case int:
		out = append(out, s.number(path, h, float64(v)))
	case string:
		out = s.fromText(out, path, v)
	}
	return out
}

func (s Source) number(path string, h hint, v float64) Value {
	kind := h.kind
	if kind == "" {
		kind = Plain
	}
	return Value{Source: s.Name, Path: path, Value: v, Kind: kind, Unit: h.unit}
}

func (s Source) fromText(out []Value, path, text string) []Value {
	for _, n := range settle(Extract(text), DecimalAuto) { // still unsettled: read the English way
		out = append(out, Value{Source: s.Name, Path: path, Value: n.Value, Kind: n.Kind, Unit: n.Unit, Text: strings.TrimSpace(n.Text)})
	}
	return out
}

// ValueKey names one value in one source, for telling values apart.
type ValueKey struct {
	Source string
	Path   string
}

// Key names the value.
func (v Value) Key() ValueKey { return ValueKey{v.Source, v.Path} }

// hasKnownUnit reports whether the source says what the value is: a share, pence, kWh, a date...
func (v Value) hasKnownUnit() bool { return !(v.Kind == Plain && v.Unit == "") }
