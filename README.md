# modbus-mqtt-gateway

Small Go service: polls a temperature register over Modbus TCP and publishes it as JSON to MQTT.
Standard library only; Modbus TCP (function 0x03) and MQTT 3.1.1 (QoS 0 publish) are implemented in
`internal/` so the protocols are visible. Production code would normally use maintained libraries.

## Layout
- `internal/modbus`: client and a tiny test server (MBAP framing, exceptions, reconnect)
- `internal/mqtt`: CONNECT and PUBLISH packets, variable-length remaining length
- `internal/gateway`: poll loop with interfaces (`Reader`, `Publisher`) so it is tested with fakes
- `cmd/sensorsim`: simulated sensor (register 0, 0.1 C units, 15 to 25 C)
- `cmd/gateway`: the service (flags or env: `MODBUS_ADDR`, `MQTT_ADDR`, `MQTT_TOPIC`)

## Run
    go test -race -cover ./...
    go run ./cmd/sensorsim &
    mosquitto -p 1883 &                        # or any MQTT broker
    go run ./cmd/gateway
    mosquitto_sub -t 'site/demo/#' -v

## Docker and Raspberry Pi
    docker build -t modbus-mqtt-gateway .
    docker buildx build --platform linux/arm64 -t modbus-mqtt-gateway:arm64 .

## Next steps (your list)
1. Run it on your Raspberry Pi / Jetson with a real Mosquitto broker.
2. Add reconnect backoff and a `-config` file; add `Last Will` and QoS 1 to the MQTT publisher.
3. Add a second register and a Modbus write; add a `/healthz` endpoint.
4. Swap in `simonvetter/modbus` and `eclipse/paho.mqtt.golang`, compare, and note what you learned.
