package gateway

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

type fakeReader struct {
	regs []uint16
	err  error
}

func (f fakeReader) ReadHoldingRegisters(start, qty uint16) ([]uint16, error) { return f.regs, f.err }

type fakePub struct {
	topic   string
	payload []byte
	err     error
}

func (f *fakePub) Publish(topic string, payload []byte) error {
	f.topic, f.payload = topic, payload
	return f.err
}

func TestConvert(t *testing.T) {
	cases := []struct {
		raw   uint16
		scale float64
		want  float64
	}{
		{215, 10, 21.5},
		{0, 10, 0},
		{0xFFF6, 10, -1.0}, // -10 as int16
		{0x8000, 10, -3276.8},
		{100, 10, 10},
	}
	for _, c := range cases {
		if got := Convert(c.raw, c.scale); got != c.want {
			t.Errorf("Convert(%d,%v)=%v want %v", c.raw, c.scale, got, c.want)
		}
	}
}

func TestPollPublishesJSON(t *testing.T) {
	p := &fakePub{}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	cfg := Config{Topic: "site/a/temp", Scale: 10}
	if err := Poll(fakeReader{regs: []uint16{215}}, p, cfg, now); err != nil {
		t.Fatal(err)
	}
	var got Reading
	if err := json.Unmarshal(p.payload, &got); err != nil {
		t.Fatal(err)
	}
	if p.topic != "site/a/temp" || got.TemperatureC != 21.5 || !got.Timestamp.Equal(now) {
		t.Fatalf("topic=%q reading=%+v", p.topic, got)
	}
}

func TestPollReadErrorDoesNotPublish(t *testing.T) {
	p := &fakePub{}
	err := Poll(fakeReader{err: errors.New("timeout")}, p, Config{Scale: 10}, time.Now())
	if err == nil || p.payload != nil {
		t.Fatalf("err=%v payload=%s", err, p.payload)
	}
}

func TestPollPublishErrorIsReturned(t *testing.T) {
	p := &fakePub{err: errors.New("broker down")}
	if err := Poll(fakeReader{regs: []uint16{1}}, p, Config{Scale: 10}, time.Now()); err == nil {
		t.Fatal("expected error")
	}
}
