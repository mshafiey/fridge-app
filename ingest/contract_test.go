// pattern: Contract-first · 001/T3 · docs/dev/patterns.md#contract-first
package main

import (
	"bytes"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func schema(t *testing.T, file string) *jsonschema.Schema {
	t.Helper()
	c := jsonschema.NewCompiler()
	c.AssertFormat() // check "uuid" and "date-time" too
	s, err := c.Compile("../contracts/" + file)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func valid(s *jsonschema.Schema, data []byte) bool {
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	return err == nil && s.Validate(v) == nil
}

// Our checks and the sensor contract must agree on every case.
func TestContractReading(t *testing.T) {
	s := schema(t, "reading.schema.json")
	for _, c := range cases {
		if got := valid(s, []byte(c.payload)); got != c.ok {
			t.Errorf("%s: schema says %v, ingest says %v", c.name, got, c.ok)
		}
	}
}

func TestContractQueuedReading(t *testing.T) {
	rec, _ := route("acme", "acme/sensors/s-1/readings", []byte(payload()), now)
	if !valid(schema(t, "queued-reading.schema.json"), rec.Value) {
		t.Errorf("queued message breaks the contract: %s", rec.Value)
	}
}
