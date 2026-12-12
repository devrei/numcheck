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
		{Source: "timing", Path: "days[0]", Kind: Date, Role: Position, ISO: "2015-01-07", Text: "2015-01-07"},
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
	json.Unmarshal([]byte(`{"price_p":33,"whole_year":{"cost_gbp":166.7},"per_use_kwh":{"typical":1.43},"average_day_wh_by_hour":[10.1],"home":2,"item":{"price":12.5},"gbp_costs":{"fee":2},"total_kwh":3,"balance":62,"prices":{"economy":130}}`), &hinted)
	for _, v := range (Source{Name: "t", Data: hinted}).Values() {
		want := map[string]string{
			"price_p": "money p", "whole_year.cost_gbp": "money £", "per_use_kwh.typical": "plain kWh",
			"average_day_wh_by_hour[0]": "plain Wh", "home": "plain ",
			"item.price": "money ", "gbp_costs.fee": "money £", "total_kwh": "plain kWh", "balance": "money ",
			"prices.economy": "money ",
		}[v.Path]
		if got := string(v.Kind) + " " + v.Unit; got != want {
			t.Errorf("%s: got %q, want %q", v.Path, got, want)
		}
	}
}

func TestValueRoles(t *testing.T) {
	var data any
	json.Unmarshal([]byte(`{
		"order_id": 1043, "sku": "SKU-20417", "phone_number": "+44 20 7946 0958", "invoice_total": 42,
		"ids": [7, 8], "booking": {"nights": 3}, "room": "Room 101", "note": "A-1044 shipped, 2.5 kg",
		"code": "none", "number": 5
	}`), &data)
	got := map[string]string{}
	for _, v := range (Source{Name: "s", Data: data}).Values() {
		got[v.Path+" "+v.Text] = string(v.Role)
	}
	want := map[string]string{
		"order_id 1043": "identifier", "sku SKU-20417": "identifier", "phone_number +44 20 7946 0958": "identifier",
		"invoice_total ": "", // only a key's last word makes it an id key
		"ids[0] 7":       "identifier", "ids[1] 8": "identifier",
		"booking.nights ": "", // an id key covers its own values, not an object's
		"room 101":        "either", "note A-1044": "identifier", "note 2.5": "",
		"number ": "", // "number" alone says nothing
	}
	if len(got) != len(want) {
		t.Errorf("got %d values %v, want %d", len(got), got, len(want))
	}
	for k, w := range want {
		if g, ok := got[k]; !ok || g != w {
			t.Errorf("%s: got role %q (present %v), want %q", k, g, ok, w)
		}
	}

	if text := (Source{Name: "t", Text: "Room 101"}).Values(); len(text) != 1 || text[0].Role != Quantity {
		t.Errorf("a text source's bare number stays a quantity: got %+v", text)
	}
}

func TestIsIDKey(t *testing.T) {
	for key, want := range map[string]bool{
		"id": true, "order_id": true, "orderId": true, "OrderID": true, "booking-ref": true, "postcode": true,
		"phone_number": true, "room_no": true, "number": false, "invoice_total": false, "idle_watts": false,
		"price_p": false, "hours": false,
	} {
		if got := isIDKey(key); got != want {
			t.Errorf("isIDKey(%q) = %v, want %v", key, got, want)
		}
	}
}
