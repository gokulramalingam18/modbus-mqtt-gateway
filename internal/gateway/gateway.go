// Package gateway polls a Modbus device and publishes the values as JSON.
package gateway

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"
)

// Reader reads holding registers (implemented by modbus.Client).
type Reader interface {
	ReadHoldingRegisters(start, qty uint16) ([]uint16, error)
}

// Publisher publishes one message (implemented by mqtt.Publisher).
type Publisher interface {
	Publish(topic string, payload []byte) error
}

type Config struct {
	Topic    string
	Register uint16        // register holding the temperature
	Scale    float64       // register units per degree Celsius, e.g. 10 for 0.1 C
	Interval time.Duration // poll interval

	// OnReading, if set, is called with each successful reading (for example to
	// keep the latest value for an HTTP endpoint).
	OnReading func(Reading)
}

type Reading struct {
	Timestamp    time.Time `json:"ts"`
	TemperatureC float64   `json:"temperature_c"`
}

// Convert turns a raw register (signed 16 bit, two's complement) into degrees C.
func Convert(raw uint16, scale float64) float64 {
	return float64(int16(raw)) / scale
}

// Poll performs one read and one publish.
func Poll(r Reader, p Publisher, cfg Config, now time.Time) error {
	regs, err := r.ReadHoldingRegisters(cfg.Register, 1)
	if err != nil {
		return err
	}
	reading := Reading{Timestamp: now.UTC(), TemperatureC: Convert(regs[0], cfg.Scale)}
	if cfg.OnReading != nil {
		cfg.OnReading(reading)
	}
	payload, err := json.Marshal(reading)
	if err != nil {
		return err
	}
	return p.Publish(cfg.Topic, payload)
}

// Run polls until ctx is cancelled. A failed poll is logged and retried on the
// next tick, so a rebooting sensor or broker never stops the gateway.
func Run(ctx context.Context, r Reader, p Publisher, cfg Config) {
	t := time.NewTicker(cfg.Interval)
	defer t.Stop()
	for {
		if err := Poll(r, p, cfg, time.Now()); err != nil {
			slog.Warn("poll failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
