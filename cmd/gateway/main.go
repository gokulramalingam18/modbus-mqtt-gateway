// Command gateway reads a temperature register over Modbus TCP and publishes it to MQTT.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/api"
	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/buffer"
	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/gateway"
	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/modbus"
	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/mqtt"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	modbusAddr := flag.String("modbus", env("MODBUS_ADDR", "127.0.0.1:5020"), "Modbus TCP address")
	mqttAddr := flag.String("mqtt", env("MQTT_ADDR", "127.0.0.1:1883"), "MQTT broker address")
	topic := flag.String("topic", env("MQTT_TOPIC", "site/demo/temperature"), "MQTT topic")
	interval := flag.Duration("interval", 2*time.Second, "poll interval")
	register := flag.Uint("register", 0, "Modbus register holding the temperature")
	scale := flag.Float64("scale", 10, "register units per degree Celsius")
	httpAddr := flag.String("http", env("HTTP_ADDR", ":8080"), "HTTP listen address for /healthz and /latest")
	bufferSize := flag.Int("buffer", 1000, "max readings to keep while the broker is down (0 disables)")
	flag.Parse()

	if *scale <= 0 {
		slog.Error("scale must be greater than zero")
		os.Exit(1)
	}

	r := modbus.NewClient(*modbusAddr, 1, 2*time.Second)
	p := mqtt.NewPublisher(*mqttAddr, "modbus-mqtt-gateway", 2*time.Second)
	defer r.Close()
	defer p.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var pub gateway.Publisher = p
	if *bufferSize > 0 {
		pub = buffer.New(p, *bufferSize)
	}

	store := &api.Store{}
	srv := &http.Server{Addr: *httpAddr, Handler: api.Handler(store)}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server failed", "err", err)
		}
	}()

	slog.Info("gateway started", "modbus", *modbusAddr, "mqtt", *mqttAddr, "topic", *topic, "http", *httpAddr, "buffer", *bufferSize)
	gateway.Run(ctx, r, pub, gateway.Config{
		Topic:     *topic,
		Register:  uint16(*register),
		Scale:     *scale,
		Interval:  *interval,
		OnReading: store.Set,
	})

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	slog.Info("gateway stopped")
}
