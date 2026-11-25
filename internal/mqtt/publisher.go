// Package mqtt is a minimal MQTT 3.1.1 publisher (QoS 0) written with the
// standard library. For production use a maintained library such as
// eclipse/paho.mqtt.golang; this keeps the protocol visible and the image small.
package mqtt

import (
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

type Publisher struct {
	addr     string
	clientID string
	timeout  time.Duration
	conn     net.Conn
}

func NewPublisher(addr, clientID string, timeout time.Duration) *Publisher {
	return &Publisher{addr: addr, clientID: clientID, timeout: timeout}
}

func (p *Publisher) Close() error {
	if p.conn == nil {
		return nil
	}
	p.conn.Write([]byte{0xE0, 0x00}) // DISCONNECT
	err := p.conn.Close()
	p.conn = nil
	return err
}

// Publish sends one QoS 0 message, connecting first if needed.
// On error the connection is dropped so the next call reconnects.
func (p *Publisher) Publish(topic string, payload []byte) error {
	if p.conn == nil {
		if err := p.connect(); err != nil {
			return err
		}
	}
	p.conn.SetWriteDeadline(time.Now().Add(p.timeout))
	if _, err := p.conn.Write(encodePublish(topic, payload)); err != nil {
		p.conn.Close()
		p.conn = nil
		return err
	}
	return nil
}

func (p *Publisher) connect() error {
	conn, err := net.DialTimeout("tcp", p.addr, p.timeout)
	if err != nil {
		return err
	}
	conn.SetDeadline(time.Now().Add(p.timeout))
	if _, err := conn.Write(encodeConnect(p.clientID, 60)); err != nil {
		conn.Close()
		return err
	}
	ack := make([]byte, 4)
	if _, err := io.ReadFull(conn, ack); err != nil {
		conn.Close()
		return err
	}
	if ack[0] != 0x20 || ack[1] != 0x02 || ack[3] != 0x00 {
		conn.Close()
		return fmt.Errorf("mqtt: connection refused, CONNACK % x", ack)
	}
	p.conn = conn
	return nil
}

func encodeConnect(clientID string, keepAlive uint16) []byte {
	var body []byte
	body = appendString(body, "MQTT")
	body = append(body, 0x04) // protocol level 3.1.1
	body = append(body, 0x02) // clean session
	body = append(body, byte(keepAlive>>8), byte(keepAlive))
	body = appendString(body, clientID)
	return append(append([]byte{0x10}, remainingLength(len(body))...), body...)
}

func encodePublish(topic string, payload []byte) []byte {
	body := appendString(nil, topic)
	body = append(body, payload...)
	return append(append([]byte{0x30}, remainingLength(len(body))...), body...)
}

func appendString(b []byte, s string) []byte {
	b = append(b, byte(len(s)>>8), byte(len(s)))
	return append(b, s...)
}

// remainingLength encodes n as an MQTT variable-length integer.
func remainingLength(n int) []byte {
	var out []byte
	for {
		d := byte(n % 128)
		n /= 128
		if n > 0 {
			d |= 0x80
		}
		out = append(out, d)
		if n == 0 {
			return out
		}
	}
}

var errMalformed = errors.New("mqtt: malformed packet")

// DecodePublish parses a QoS 0 PUBLISH packet; it is used by tests and the fake broker.
func DecodePublish(r io.Reader) (topic string, payload []byte, err error) {
	first := make([]byte, 1)
	if _, err = io.ReadFull(r, first); err != nil {
		return
	}
	if first[0]>>4 != 3 {
		return "", nil, errMalformed
	}
	n, mult := 0, 1
	for {
		b := make([]byte, 1)
		if _, err = io.ReadFull(r, b); err != nil {
			return
		}
		n += int(b[0]&0x7F) * mult
		if b[0]&0x80 == 0 {
			break
		}
		mult *= 128
	}
	body := make([]byte, n)
	if _, err = io.ReadFull(r, body); err != nil {
		return
	}
	if len(body) < 2 {
		return "", nil, errMalformed
	}
	tl := int(body[0])<<8 | int(body[1])
	if len(body) < 2+tl {
		return "", nil, errMalformed
	}
	return string(body[2 : 2+tl]), body[2+tl:], nil
}
