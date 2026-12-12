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
	Role   Role    `json:"role,omitempty"` // identifier under an id key or for a code; either for a bare number in a JSON string; position for a date or time
	ISO    string  `json:"iso,omitempty"`  // a position's ISO 8601 form: "2015-01-07", "16:00"
	Unit   string  `json:"unit,omitempty"` // "p", "£", "kWh", ...; empty when nothing says
	Text   string  `json:"text,omitempty"` // as written, for numbers in text and for dates
}

// Values lists the numbers in a source, in document order (object keys sorted).
// Numbers inside JSON strings ("33p/kWh", "2015-01-07") count too. Values under an id key
// ("order_id", "sku", "phone") are identifiers, and so are codes like "A-1043" anywhere. A bare
// whole number inside a JSON string ("Room 101") may name or count, so its Role is Either.
func (s Source) Values() []Value {
	var out []Value
	if s.Text != "" {
		out = s.fromText(out, "", s.Text)
	}
	if s.Data != nil {
		out = s.walk(out, "", hint{}, Quantity, s.Data)
	}
	return out
}

// hint is what a JSON key says about the numbers under it: "price_p" holds pence, "cost_gbp" pounds,
// "wh_by_hour" watt-hours, "share_of_uses" fractions. A key without a hint passes its parent's on.
type hint struct {
	kind Kind
	unit string
}

// idKeyWords end a key whose values name things: "order_id", "booking_ref", "postcode", "sku". Only
// the key's last word counts, so "invoice" makes "invoice" an id key but not "invoice_total".
var idKeyWords = map[string]bool{
	"id": true, "ids": true, "uid": true, "uuid": true, "guid": true, "code": true, "codes": true,
	"sku": true, "skus": true, "ref": true, "reference": true, "serial": true, "pin": true,
	"zip": true, "zipcode": true, "postcode": true,
	"phone": true, "tel": true, "telephone": true, "fax": true, "msisdn": true,
	"iban": true, "isbn": true, "ean": true, "upc": true, "gtin": true,
	"account": true, "ticket": true, "invoice": true, "tracking": true, "booking": true,
}

// numberWords end a key whose values name things when another word comes first: "phone_number",
// "order_no", "room_nr". A key that is only "number" says nothing.
var numberWords = map[string]bool{"number": true, "no": true, "nr": true, "num": true}

// isIDKey reports whether a key's values name things.
func isIDKey(key string) bool {
	words := keyWords(key)
	if len(words) == 0 {
		return false
	}
	last := strings.ToLower(words[len(words)-1])
	return idKeyWords[last] || numberWords[last] && len(words) > 1
}

// keyWords splits a key into its words, at anything but an ASCII letter or digit, and where a
// lower-case letter meets a capital: "orderId" is "order", "Id".
func keyWords(key string) []string {
	var words []string
	start := 0
	for i, r := range key {
		lower := r >= 'a' && r <= 'z'
		alnum := lower || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
		switch {
		case !alnum:
			if i > start {
				words = append(words, key[start:i])
			}
			start = i + len(string(r))
		case r >= 'A' && r <= 'Z' && i > start && key[i-1] >= 'a' && key[i-1] <= 'z':
			words = append(words, key[start:i])
			start = i
		}
	}
	if start < len(key) {
		words = append(words, key[start:])
	}
	return words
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

// moneyWords are key words for an amount of money that don't say the currency: "price",
// "balance". A value under one is money in an unnamed currency, as schema.org's price is, whose
// currency is a separate property. "total" is left out: it counts things as often ("total_items").
var moneyWords = map[string]bool{
	"price": true, "prices": true, "cost": true, "costs": true, "amount": true, "amounts": true,
	"balance": true, "refund": true, "fee": true, "fees": true, "fare": true, "fares": true, "charge": true,
}

// keyHint says what the values under key are, given what its parent key says. A word naming a
// unit or currency wins ("price_eur", "cost_kwh"); a money word gives money in an unnamed currency,
// unless the parent already names one.
func keyHint(key string, parent hint) hint {
	toks := strings.FieldsFunc(strings.ToLower(key), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	for _, tok := range toks {
		if h, ok := keyHints[tok]; ok {
			return h
		}
	}
	if parent.kind != Money {
		for _, tok := range toks {
			if moneyWords[tok] {
				return hint{Money, ""}
			}
		}
	}
	return parent
}

// walk lists the values in v, which sits at path under the hint h. role is Identifier under an id
// key; the key covers its own values (and lists of them), not the objects below it.
func (s Source) walk(out []Value, path string, h hint, role Role, v any) []Value {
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
			childRole := Quantity
			if isIDKey(k) {
				childRole = Identifier
			}
			out = s.walk(out, p, keyHint(k, h), childRole, v[k])
		}
	case []any:
		for i, e := range v {
			out = s.walk(out, path+"["+strconv.Itoa(i)+"]", h, role, e)
		}
	case float64:
		out = append(out, s.number(path, h, role, v))
	case json.Number:
		if f, err := v.Float64(); err == nil {
			out = append(out, s.number(path, h, role, f))
		}
	case int:
		out = append(out, s.number(path, h, role, float64(v)))
	case string:
		if role == Identifier {
			out = s.code(out, path, v)
		} else {
			out = s.fromText(out, path, v)
		}
	}
	return out
}

func (s Source) number(path string, h hint, role Role, v float64) Value {
	if role == Identifier {
		return Value{Source: s.Name, Path: path, Value: v, Kind: Plain, Role: Identifier, Text: strconv.FormatFloat(v, 'f', -1, 64)}
	}
	kind := h.kind
	if kind == "" {
		kind = Plain
	}
	return Value{Source: s.Name, Path: path, Value: v, Kind: kind, Unit: h.unit}
}

// code is a string under an id key: one identifier, the whole string ("A-1043", "+44 20 7946 0958").
// A string without digits holds no number, so it gives nothing.
func (s Source) code(out []Value, path, text string) []Value {
	text = strings.TrimSpace(text)
	if digitCount(normalize(text).text) == 0 {
		return out
	}
	return append(out, Value{Source: s.Name, Path: path, Kind: Plain, Role: Identifier, Text: text})
}

func (s Source) fromText(out []Value, path, text string) []Value {
	for _, n := range settleDates(settle(Extract(text), DecimalAuto), DatesAuto) { // still unsettled: read the English way
		role := n.Role
		if path != "" && role == Quantity && isBareWhole(n) {
			role = Either // "Room 101": a JSON string's bare number may name or count
		}
		v := Value{Source: s.Name, Path: path, Value: n.Value, Kind: n.Kind, Role: role, ISO: n.ISO, Unit: n.Unit, Text: strings.TrimSpace(n.Text)}
		out = append(out, v)
		if n.Kind == Date && n.Other != nil {
			v.ISO = n.Other.ISO // 07/01/2015 with nothing to settle it: either day may be meant
			out = append(out, v)
		}
	}
	return out
}

// isBareWhole reports whether n is a whole number with nothing written around it: no unit, sign,
// scale word, decimals or words. Only such a number may be an identifier as well as a count.
func isBareWhole(n Number) bool {
	return isBare(n) && n.Decimals == 0 && n.Other == nil && !n.Signed && !n.Words && n.Scale == 0
}

// ValueKey names one value in one source, for telling values apart. A text, or a JSON string, holds
// many numbers under one path, so the number itself is part of the key.
type ValueKey struct {
	Source string
	Path   string
	Text   string
	Value  float64
}

// Key names the value.
func (v Value) Key() ValueKey { return ValueKey{v.Source, v.Path, v.Text, v.Value} }

// hasKnownUnit reports whether the source says what the value is: a share, pence, kWh, a date...
func (v Value) hasKnownUnit() bool { return !(v.Kind == Plain && v.Unit == "") }
