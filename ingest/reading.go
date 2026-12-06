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
var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const maxAhead = 5 * time.Minute // sensor clocks drift a little; more means a broken clock

type input struct {
	ReadingID    *string  `json:"reading_id"`
	MeasuredAt   *string  `json:"measured_at"`
	TemperatureC *float64 `json:"temperature_c"`
	HumidityPct  *float64 `json:"humidity_pct"`
}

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
	var in input
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return queued{}, fmt.Errorf("bad json: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return queued{}, errors.New("bad json: data after the object")
	}
	if in.ReadingID == nil || in.MeasuredAt == nil || in.TemperatureC == nil || in.HumidityPct == nil {
		return queued{}, errors.New("missing field")
	}
	if !uuidRe.MatchString(*in.ReadingID) {
		return queued{}, errors.New("reading_id is not a UUID")
	}
	at, err := time.Parse(time.RFC3339, *in.MeasuredAt)
	if err != nil {
		return queued{}, errors.New("measured_at is not an RFC 3339 time")
	}
	if at.After(now.Add(maxAhead)) {
		return queued{}, errors.New("measured_at is in the future")
	}
	if t := *in.TemperatureC; t < -50 || t > 60 {
		return queued{}, errors.New("temperature_c out of physical limits")
	}
	if h := *in.HumidityPct; h < 0 || h > 100 {
		return queued{}, errors.New("humidity_pct out of physical limits")
	}
	return queued{ReadingID: *in.ReadingID, MeasuredAt: at.UTC(), TemperatureC: *in.TemperatureC,
		HumidityPct: *in.HumidityPct, ReceivedAt: now.UTC()}, nil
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
			value, _ := json.Marshal(q) // plain struct: cannot fail
			return &kgo.Record{Topic: prefix + ".readings", Key: []byte(sensor), Value: value}, true
		}
	}
	return &kgo.Record{Topic: prefix + ".readings.dlq", Key: []byte(sensor), Value: payload, Headers: []kgo.RecordHeader{
		{Key: "error", Value: []byte(err.Error())},
		{Key: "mqtt_topic", Value: []byte(topic)},
		{Key: "received_at", Value: []byte(now.UTC().Format(time.RFC3339Nano))},
	}}, false
}
