package numcheck

import (
	"encoding/json"
	"testing"
)

func TestValues(t *testing.T) {
	var data any
	if err := json.Unmarshal([]byte(`{"shares":{"before":0.4127,"in":0.32},"price":"33p/kWh","days":["2015-01-07",[1.5,2]],"ok":true,"none":null}`), &data); err != nil {
		t.Fatal(err)
	}
	got := Source{Name: "timing", Data: data}.Values()
	want := []Value{
		{Source: "timing", Path: "days[0]", Kind: Date, Text: "2015-01-07"},
		{Source: "timing", Path: "days[1][0]", Value: 1.5, Kind: Plain},
		{Source: "timing", Path: "days[1][1]", Value: 2, Kind: Plain},
		{Source: "timing", Path: "price", Value: 33, Kind: Money, Unit: "p", Text: "33p"},
		{Source: "timing", Path: "shares.before", Value: 0.4127, Kind: Share},
		{Source: "timing", Path: "shares.in", Value: 0.32, Kind: Share},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d values %+v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("#%d: got %+v, want %+v", i, got[i], want[i])
		}
	}

	text := Source{Name: "note", Text: "Peak is 16:00 to 19:00."}.Values()
	if len(text) != 2 || text[0].Value != 16 || text[0].Kind != Time || text[1].Path != "" {
		t.Errorf("text source: got %+v", text)
	}

	var hinted any
	json.Unmarshal([]byte(`{"price_p":33,"whole_year":{"cost_gbp":166.7},"per_use_kwh":{"typical":1.43},"average_day_wh_by_hour":[10.1],"home":2}`), &hinted)
	for _, v := range (Source{Name: "t", Data: hinted}).Values() {
		want := map[string]string{
			"price_p": "money p", "whole_year.cost_gbp": "money £", "per_use_kwh.typical": "plain kWh",
			"average_day_wh_by_hour[0]": "plain Wh", "home": "plain ",
		}[v.Path]
		if got := string(v.Kind) + " " + v.Unit; got != want {
			t.Errorf("%s: got %q, want %q", v.Path, got, want)
		}
	}
}
