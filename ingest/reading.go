package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

// Same limits as contracts/reading.schema.json.
var rfc3339Re = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[Tt]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})$`)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const maxAhead = 5 * time.Minute // sensor clocks drift a little; more means a broken clock

// A reset sensor clock reports 1970 or year 0; the database refuses year 0 and would block a whole batch.
var minTime = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

var fields = map[string]bool{"reading_id": true, "measured_at": true, "temperature_c": true, "humidity_pct": true}

// queued is the message on <prefix>.readings (contracts/queued-reading.schema.json).
type queued struct {
	ReadingID    string    `json:"reading_id"`
	MeasuredAt   time.Time `json:"measured_at"`
	TemperatureC float64   `json:"temperature_c"`
	HumidityPct  float64   `json:"humidity_pct"`
	SensorID     string    `json:"sensor_id"`
	ReceivedAt   time.Time `json:"received_at"`
}

// parseReading checks every field for real: one bad value would block a whole DB batch later.
func parseReading(payload []byte, now time.Time) (queued, error) {
	// A map, not a struct: encoding/json matches struct field names without case.
	var raw map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(payload))
	if err := dec.Decode(&raw); err != nil {
		return queued{}, fmt.Errorf("bad json: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return queued{}, errors.New("bad json: data after the object")
	}
	for k := range raw {
		if !fields[k] {
			return queued{}, fmt.Errorf("unknown field %q", k)
		}
	}
	var id, measured string
	var temp, hum float64
	for name, dst := range map[string]any{"reading_id": &id, "measured_at": &measured, "temperature_c": &temp, "humidity_pct": &hum} {
		v, ok := raw[name]
		if !ok || string(v) == "null" {
			return queued{}, fmt.Errorf("missing %s", name)
		}
		if err := json.Unmarshal(v, dst); err != nil {
			return queued{}, fmt.Errorf("bad %s: %w", name, err)
		}
	}
	if !uuidRe.MatchString(id) {
		return queued{}, errors.New("reading_id is not a UUID")
	}
	// Syntax first: time.Parse also takes "," before the fraction and one-digit hours.
	at, err := time.Parse(time.RFC3339, strings.ToUpper(measured)) // RFC 3339 allows "t" and "z"
	if err != nil || !rfc3339Re.MatchString(measured) {
		return queued{}, errors.New("measured_at is not an RFC 3339 time")
	}
	if at.After(now.Add(maxAhead)) {
		return queued{}, errors.New("measured_at is in the future")
	}
	if at.Before(minTime) {
		return queued{}, errors.New("measured_at is before 2020: sensor clock not set")
	}
	if temp < -50 || temp > 60 {
		return queued{}, errors.New("temperature_c out of physical limits")
	}
	if hum < 0 || hum > 100 {
		return queued{}, errors.New("humidity_pct out of physical limits")
	}
	return queued{ReadingID: id, MeasuredAt: at.UTC(), TemperatureC: temp, HumidityPct: hum, ReceivedAt: now.UTC()}, nil
}

// sensorFromTopic reads the ID from <prefix>/sensors/<id>/readings; the broker ACL ties it to the cert.
func sensorFromTopic(topic, prefix string) (string, bool) {
	p := strings.Split(topic, "/")
	if len(p) != 4 || p[0] != prefix || p[1] != "sensors" || p[2] == "" || p[3] != "readings" {
		return "", false
	}
	return p[2], true
}

// pattern: Dead-letter channel · 001/T3 · docs/dev/patterns.md#dead-letter-channel
// route turns one MQTT message into a record: good → <prefix>.readings, bad → <prefix>.readings.dlq.
func route(prefix, topic string, payload []byte, now time.Time) (rec *kgo.Record, good bool) {
	sensor, ok := sensorFromTopic(topic, prefix)
	err := errors.New("unexpected topic")
	if ok {
		var q queued
		if q, err = parseReading(payload, now); err == nil {
			q.SensorID = sensor
			var value []byte // marshal can fail: a year that becomes < 0 in UTC
			if value, err = json.Marshal(q); err == nil {
				return &kgo.Record{Topic: prefix + ".readings", Key: []byte(sensor), Value: value}, true
			}
		}
	}
	return deadLetter(prefix, topic, payload, now, err), false
}

// deadLetter keeps the raw payload and says why it was refused.
func deadLetter(prefix, topic string, payload []byte, now time.Time, err error) *kgo.Record {
	sensor, _ := sensorFromTopic(topic, prefix)
	return &kgo.Record{Topic: prefix + ".readings.dlq", Key: []byte(sensor), Value: payload, Headers: []kgo.RecordHeader{
		{Key: "error", Value: []byte(err.Error())},
		{Key: "mqtt_topic", Value: []byte(topic)},
		{Key: "received_at", Value: []byte(now.UTC().Format(time.RFC3339Nano))},
	}}
}
