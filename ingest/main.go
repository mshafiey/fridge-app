// Ingest: reads sensor readings from the MQTT broker and only writes them to Redpanda.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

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
