# Demo and explanation guide (5 minutes)

## The one-sentence pitch
"A small Go service that reads a sensor over Modbus TCP and publishes it to MQTT: the same job a Mobile Node does, with the protocols written by hand so I can explain every byte, and tested without any hardware."

## Architecture (draw this on paper or say it)
    sensorsim (Modbus TCP server, register 0)  ->  gateway (poll loop)  ->  Mosquitto (MQTT broker)  ->  subscriber
Packages: internal/modbus (client + test server), internal/mqtt (publisher), internal/gateway (poll loop behind two interfaces), cmd/gateway, cmd/sensorsim.

## Demo script
1. Show the tree and `go test -race -cover ./...` (green). Say: "the gateway is tested with fakes, so no sensor or broker is needed."
2. `docker compose up --build` (or three terminals: sensorsim, mosquitto, gateway).
3. In another terminal: `mosquitto_sub -t 'site/demo/#' -v`. Point at the JSON: timestamp and temperature_c.
4. Failure demo: `docker compose stop mosquitto`. Show the "poll failed" warnings in the gateway log, the gateway keeps running. `docker compose start mosquitto`. Readings resume.
5. Say the honest limit: "QoS 0 and no buffer, so readings during the outage are lost. The fix is a bounded buffer with replay, or QoS 1; it trades memory for completeness."
6. Show the systemd unit (`deploy/modbus-mqtt-gateway.service`): Restart=always, DynamicUser, read-only filesystem.
7. Show CI on GitHub (vet, tests, arm64 build).

## What to explain (pick 4)
- **Modbus frame:** MBAP header (transaction id, protocol id 0, length, unit id), function 0x03, read holding registers; exception responses set the top bit of the function code (codes 01 to 04).
- **Signed values and scale:** register is int16 two's complement, raw/10 gives degrees.
- **MQTT publish:** CONNECT then PUBLISH, remaining length is a variable-length integer; QoS 0 means fire and forget.
- **Interfaces and fakes:** Reader and Publisher interfaces in the gateway package, so tests inject fakes.
- **Context and ticker:** Run loops until the context is cancelled (SIGTERM), a failed poll is logged and retried next tick.
- **Why stdlib only:** so the protocols are visible. In production I would use maintained libraries (simonvetter/modbus, paho) and I know what they do for me.

## Likely follow-ups
- *Why not use a library?* To learn the protocols; production would use a library, and I'd compare.
- *What happens if the broker is down?* Poll fails, logged, retried next tick; data in that window is lost with QoS 0.
- *How would you make it reliable in the field?* QoS 1, bounded buffer with replay, reconnect backoff, Last Will, watchdog, TLS on 8883.
- *Did you use AI?* Yes, for the first version. I ran it, tested it, extended it (flags, tests, CI) and can explain every part.
- *What would you do next?* REST /healthz and /latest, buffering, config file, TLS.
