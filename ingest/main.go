// Ingest: reads sensor readings from the MQTT broker and only writes them to Redpanda.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/twmb/franz-go/pkg/kgo"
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

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// franz-go defaults: idempotent producer, acks=all, retries until delivered.
	kafka, err := kgo.NewClient(kgo.SeedBrokers(cfg.brokers...))
	if err != nil {
		return err
	}
	defer kafka.Close()

	fail := make(chan error, 1)
	mq, err := connectMQTT(cfg, kafka, fail)
	if err != nil {
		return err
	}
	defer mq.disconnect()

	go func() {
		fail <- serveHTTP(cfg.httpAddr, func(ctx context.Context) error { return ready(ctx, mq, kafka) })
	}()
	log.Printf("ingest running: prefix %q", cfg.prefix)
	select {
	case <-ctx.Done():
		// Take no new readings, then let pending records finish so their acks go out before we disconnect.
		mq.stopping.Store(true)
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return kafka.Flush(flushCtx)
	case err := <-fail:
		return err
	}
}

func ready(ctx context.Context, mq *mqttIn, kafka *kgo.Client) error {
	if !mq.ready() {
		return errors.New("mqtt not connected or not subscribed")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return kafka.Ping(ctx)
}

// pattern: Health endpoints · 001/T3 · docs/dev/patterns.md#health-endpoints
func serveHTTP(addr string, ready func(context.Context) error) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok\n")) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := ready(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok\n"))
	})
	mux.Handle("/metrics", promhttp.Handler())
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return srv.ListenAndServe()
}
