package numcheck

import (
	"encoding/json"
	"testing"
)

func TestCounts(t *testing.T) {
	var data any
	json.Unmarshal([]byte(`{"reservation":{"passengers":[{"first_name":"A"},{"first_name":"B"}],"flights":[{"price":77},{"price":94},{"price":89}]},"variants":{"a":{"price":1},"b":{"price":2},"c":{"price":3},"d":{"price":4}},"entries":[1,2,3,4,5],"user":{"saved_passengers":[{"first_name":"C"}]}}`), &data)
	sources := []Source{{Name: "t", Data: data}}
	for answer, want := range map[string]string{
		"Total for 2 passengers.": "2 found (t: reservation.passengers, 2 as the number of entries) high",
		"3 flights in all.":       "3 found (t: reservation.flights, 3 as the number of entries) high",
		"2 checked passengers.":   "2 found (t: reservation.passengers, 2 as the number of entries) high", // the second word
		"4 variants.":             "4 found (t: variants, 4 as the number of entries) high",               // an object's keys
		"1 saved passenger.":      "1 found (t: user.saved_passengers, 1 as the number of entries) high",
		"Only 1 passenger here.":  "1 weak: a single digit (t: variants.a.price) low", // not saved_passengers
		"5 entry, then":           "5 found (t: entries, 5 as the number of entries) high",
		// Not counts.
		"1 passenger.":    "1 weak: a single digit (t: variants.a.price) low", // the list has two; an entry has no name
		"It ran 2 times.": "2 weak: a single digit (t: variants.b.price) low", // no list named times
		"3 passengers.":   "3 weak: a single digit (t: variants.c.price) low", // the wrong size
	} {
		if got := Check(answer, sources)[0]; got.Explain()+" "+string(got.Confidence) != want {
			t.Errorf("%s\n  got  %q\n  want %q", answer, got.Explain()+" "+string(got.Confidence), want)
		}
	}
}
