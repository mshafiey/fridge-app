package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type config struct {
	prefix, mqttURL, caFile, certFile, keyFile, clientID, httpAddr string
	brokers                                                        []string
}

// pattern: Config from env · 001/T3 · docs/dev/patterns.md#config-from-env
func loadConfig() (config, error) {
	var missing []string
	need := func(name string) string {
		v := os.Getenv(name)
		if v == "" {
			missing = append(missing, name)
		}
		return v
	}
	host, hostErr := os.Hostname()
	c := config{
		prefix:   need("CUSTOMER_PREFIX"),
		mqttURL:  need("MQTT_URL"),
		caFile:   need("MQTT_CA_FILE"),
		certFile: need("MQTT_CERT_FILE"),
		keyFile:  need("MQTT_KEY_FILE"),
		brokers:  splitTrim(need("KAFKA_BROKERS")),
		clientID: os.Getenv("MQTT_CLIENT_ID"),
		httpAddr: envOr("HTTP_ADDR", ":8080"),
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("missing env: %s", strings.Join(missing, ", "))
	}
	if !strings.HasPrefix(c.mqttURL, "mqtts://") && !strings.HasPrefix(c.mqttURL, "ssl://") && !strings.HasPrefix(c.mqttURL, "tls://") {
		return c, fmt.Errorf("MQTT_URL %q: only TLS (mqtts://, ssl://, tls://); the broker needs mTLS", c.mqttURL)
	}
	if !prefixRe.MatchString(c.prefix) { // goes into MQTT filters and Kafka topic names
		return c, fmt.Errorf("CUSTOMER_PREFIX %q: use only a-z, 0-9 and -", c.prefix)
	}
	if c.clientID == "" { // client IDs are broker-wide: two customers' "ingest-0" must not clash
		if hostErr != nil || host == "" { // replicas would share one ID and kick each other off
			return c, fmt.Errorf("no hostname for the MQTT client ID: set MQTT_CLIENT_ID (%v)", hostErr)
		}
		c.clientID = c.prefix + "-" + host
	}
	if len(c.brokers) == 0 {
		return c, errors.New("KAFKA_BROKERS has no broker")
	}
	return c, nil
}

var prefixRe = regexp.MustCompile(`^[a-z0-9-]+$`)

func splitTrim(list string) []string {
	var parts []string
	for _, p := range strings.Split(list, ",") {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
