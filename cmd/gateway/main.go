// Command gateway reads a temperature register over Modbus TCP and publishes it to MQTT.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	slog.Info("gateway started", "modbus", *modbusAddr, "mqtt", *mqttAddr, "topic", *topic)
	gateway.Run(ctx, r, p, gateway.Config{Topic: *topic, Register: uint16(*register), Scale: *scale, Interval: *interval})
	slog.Info("gateway stopped")
}
