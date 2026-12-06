package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/twmb/franz-go/pkg/kgo"
)

var queuedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "ingest_readings_total",
	Help: "Readings confirmed by Redpanda, by topic: readings or dlq.",
}, []string{"topic"})

type mqttIn struct {
	client     mqtt.Client
	subscribed atomic.Bool
	stopping   atomic.Bool // set on shutdown: new readings are left unacked for the next process
}

func (m *mqttIn) ready() bool { return m.subscribed.Load() && m.client.IsConnectionOpen() }
func (m *mqttIn) disconnect() { m.client.Disconnect(250) }

func sendFail(fail chan<- error, err error) {
	select {
	case fail <- err:
	default: // one error is enough to stop
	}
}

// pattern: Competing consumers · 001/T3 · docs/dev/patterns.md#competing-consumers
// A shared subscription lets more ingest replicas split the readings.
func connectMQTT(cfg config, kafka *kgo.Client, fail chan<- error) (*mqttIn, error) {
	tlsCfg, err := clientTLS(cfg)
	if err != nil {
		return nil, err
	}
	in := &mqttIn{}
	filter := fmt.Sprintf("$share/ingest/%s/sensors/+/readings", cfg.prefix)
	opts := mqtt.NewClientOptions().
		AddBroker(cfg.mqttURL).
		SetClientID(cfg.clientID).
		SetTLSConfig(tlsCfg).
		// Persistent session: unacked readings come back after a restart. Needs a stable
		// client ID per replica (StatefulSet pod name), see ADR-0020.
		SetCleanSession(false).
		// No auto-reconnect: an ack sent after a reconnect could confirm the wrong message.
		// We exit instead; the restart reconnects cleanly and gets every unacked reading again.
		SetAutoReconnect(false).
		SetAutoAckDisabled(true).
		SetOrderMatters(false).
		SetDefaultPublishHandler(in.onReading(cfg.prefix, kafka, fail)).
		SetConnectionLostHandler(func(_ mqtt.Client, err error) {
			in.subscribed.Store(false)
			sendFail(fail, fmt.Errorf("mqtt connection lost: %w", err))
		}).
		SetOnConnectHandler(func(c mqtt.Client) {
			t := c.Subscribe(filter, 1, nil).(*mqtt.SubscribeToken) // nil: use the default handler
			t.Wait()
			if t.Error() != nil {
				sendFail(fail, fmt.Errorf("mqtt subscribe: %w", t.Error()))
				return
			}
			if t.Result()[filter] == 0x80 { // paho returns no error when the broker refuses (e.g. ACL)
				sendFail(fail, errors.New("mqtt subscribe refused by broker"))
				return
			}
			in.subscribed.Store(true)
		})
	in.client = mqtt.NewClient(opts)
	if t := in.client.Connect(); t.WaitTimeout(30*time.Second) && t.Error() != nil {
		return nil, fmt.Errorf("mqtt connect: %w", t.Error())
	} else if !in.client.IsConnectionOpen() {
		return nil, errors.New("mqtt connect: timeout")
	}
	return in, nil
}

// pattern: Save-then-confirm · 001/T3 · docs/dev/patterns.md#save-then-confirm
// The MQTT ack goes out only after Redpanda confirms the record, so a crash loses nothing.
func (in *mqttIn) onReading(prefix string, kafka *kgo.Client, fail chan<- error) mqtt.MessageHandler {
	return func(_ mqtt.Client, m mqtt.Message) {
		if in.stopping.Load() {
			return
		}
		rec, good := route(prefix, m.Topic(), m.Payload(), time.Now())
		topic := "readings"
		if !good {
			topic = "dlq"
		}
		kafka.Produce(context.Background(), rec, func(r *kgo.Record, err error) {
			// A good reading Redpanda refuses is never moved to the DLQ: we stop unacked, so the
			// broker keeps it until Redpanda is fixed. The DLQ is only for bad input.
			if err != nil {
				sendFail(fail, fmt.Errorf("produce to %s: %w", r.Topic, err))
				return
			}
			queuedTotal.WithLabelValues(topic).Inc()
			m.Ack()
		})
	}
}

func clientTLS(cfg config) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(cfg.certFile, cfg.keyFile)
	if err != nil {
		return nil, err
	}
	ca, err := os.ReadFile(cfg.caFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		return nil, errors.New("no CA certificate in " + cfg.caFile)
	}
	return &tls.Config{Certificates: []tls.Certificate{cert}, RootCAs: pool, MinVersion: tls.VersionTLS12}, nil
}
