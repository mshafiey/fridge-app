package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 5, 10, 20, 0, 0, time.UTC)

const goodID = `"0b9c6f1e-8d2a-4c3b-9e7f-1a2b3c4d5e6f"`

func payload(fields ...string) string {
	all := map[string]string{"reading_id": goodID, "measured_at": `"2026-12-05T10:15:00Z"`, "temperature_c": "4.2", "humidity_pct": "71"}
	for i := 0; i < len(fields); i += 2 {
		all[fields[i]] = fields[i+1]
	}
	var parts []string
	for k, v := range all {
		if v != "" { // "" means: leave the field out
			parts = append(parts, `"`+k+`":`+v)
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// cases are shared with the contract test: the schema must agree with each verdict.
var cases = []struct {
	name, payload string
	ok            bool
}{
	{"good", payload(), true},
	{"edge limits", payload("temperature_c", "-50", "humidity_pct", "100"), true},
	{"time with offset", payload("measured_at", `"2026-12-05T12:15:00+02:00"`), true},
	{"not json", "hi", false},
	{"array", "[]", false},
	{"null", "null", false},
	{"data after object", payload() + "{}", false},
	{"unknown field", payload("extra", "1"), false},
	{"key in other case", strings.Replace(payload(), "temperature_c", "Temperature_C", 1), false},
	{"lower-case t and z", payload("measured_at", `"2026-12-05t10:15:00z"`), true},
	{"missing reading_id", payload("reading_id", ""), false},
	{"missing humidity", payload("humidity_pct", ""), false},
	{"reading_id null", payload("reading_id", "null"), false},
	{"reading_id not uuid", payload("reading_id", `"abc"`), false},
	{"reading_id uuid without dashes", payload("reading_id", `"0b9c6f1e8d2a4c3b9e7f1a2b3c4d5e6f"`), false},
	{"bad time", payload("measured_at", `"yesterday"`), false},
	{"time without zone", payload("measured_at", `"2026-12-05T10:15:00"`), false},
	{"comma before fraction", payload("measured_at", `"2026-12-05T10:15:00,5Z"`), false},
	{"one-digit hour", payload("measured_at", `"2026-12-05T9:15:00Z"`), false},
	{"fraction", payload("measured_at", `"2026-12-05T10:15:00.123Z"`), true},
	{"temperature as string", payload("temperature_c", `"4.2"`), false},
	{"too cold", payload("temperature_c", "-50.1"), false},
	{"too hot", payload("temperature_c", "60.1"), false},
	{"humidity below 0", payload("humidity_pct", "-1"), false},
	{"humidity above 100", payload("humidity_pct", "100.5"), false},
}

func TestParseReading(t *testing.T) {
	for _, c := range cases {
		_, err := parseReading([]byte(c.payload), now)
		if (err == nil) != c.ok {
			t.Errorf("%s: ok=%v, got err %v", c.name, c.ok, err)
		}
	}
}

func TestParseReadingTime(t *testing.T) {
	for name, tc := range map[string]struct {
		at string
		ok bool
	}{
		"5 min ahead is fine":   {"2026-12-05T10:25:00Z", true},
		"more than 5 min ahead": {"2026-12-05T10:25:01Z", false},
		"old buffered is kept":  {"2026-11-01T00:00:00Z", true},
		"clock reset to 1970":   {"1970-01-01T00:00:00Z", false},
		"year 0":                {"0000-06-01T00:00:00Z", false},
	} {
		_, err := parseReading([]byte(payload("measured_at", `"`+tc.at+`"`)), now)
		if (err == nil) != tc.ok {
			t.Errorf("%s: got err %v", name, err)
		}
	}
}

func TestRouteGood(t *testing.T) {
	rec, good := route("acme", "acme/sensors/s-1/readings", []byte(payload()), now)
	if !good || rec.Topic != "acme.readings" || string(rec.Key) != "s-1" {
		t.Fatalf("got good=%v topic=%s key=%s", good, rec.Topic, rec.Key)
	}
	var q queued
	if err := json.Unmarshal(rec.Value, &q); err != nil {
		t.Fatal(err)
	}
	if q.SensorID != "s-1" || !q.ReceivedAt.Equal(now) || q.TemperatureC != 4.2 {
		t.Errorf("got %+v", q)
	}
}

func TestRouteBadGoesToDLQ(t *testing.T) {
	for name, tc := range map[string]struct{ topic, payload string }{
		"bad reading":     {"acme/sensors/s-1/readings", "hi"},
		"other prefix":    {"other/sensors/s-1/readings", payload()},
		"no sensor in it": {"acme/sensors//readings", payload()},
		"year 0":          {"acme/sensors/s-1/readings", payload("measured_at", `"0000-01-01T00:00:00+01:00"`)},
	} {
		rec, good := route("acme", tc.topic, []byte(tc.payload), now)
		if good || rec.Topic != "acme.readings.dlq" || string(rec.Value) != tc.payload {
			t.Errorf("%s: got good=%v topic=%s", name, good, rec.Topic)
		}
		if len(rec.Headers) == 0 || rec.Headers[0].Key != "error" {
			t.Errorf("%s: no error header", name)
		}
	}
}
