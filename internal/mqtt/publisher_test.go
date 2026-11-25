package mqtt

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestRemainingLength(t *testing.T) {
	cases := map[int][]byte{
		0:     {0x00},
		127:   {0x7F},
		128:   {0x80, 0x01},
		16383: {0xFF, 0x7F},
		16384: {0x80, 0x80, 0x01},
	}
	for n, want := range cases {
		got := remainingLength(n)
		if string(got) != string(want) {
			t.Fatalf("n=%d got % x want % x", n, got, want)
		}
	}
}

type msg struct {
	topic   string
	payload string
}

// fakeBroker accepts one connection, answers CONNACK, then reports PUBLISH packets.
func fakeBroker(t *testing.T) (string, chan msg) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	out := make(chan msg, 8)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		hdr := make([]byte, 2)
		io.ReadFull(conn, hdr) // fixed header of CONNECT (small packet, length < 128)
		body := make([]byte, hdr[1])
		io.ReadFull(conn, body)
		conn.Write([]byte{0x20, 0x02, 0x00, 0x00})
		for {
			topic, payload, err := DecodePublish(conn)
			if err != nil {
				return
			}
			out <- msg{topic, string(payload)}
		}
	}()
	return l.Addr().String(), out
}

func TestPublishReachesBroker(t *testing.T) {
	addr, out := fakeBroker(t)
	p := NewPublisher(addr, "gw-1", time.Second)
	defer p.Close()
	if err := p.Publish("site/a/temp", []byte(`{"t":21.5}`)); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-out:
		if m.topic != "site/a/temp" || m.payload != `{"t":21.5}` {
			t.Fatalf("got %+v", m)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("broker received nothing")
	}
}

func TestPublishFailsWhenBrokerDown(t *testing.T) {
	p := NewPublisher("127.0.0.1:1", "gw-1", 200*time.Millisecond)
	if err := p.Publish("x", []byte("y")); err == nil {
		t.Fatal("expected error")
	}
}
