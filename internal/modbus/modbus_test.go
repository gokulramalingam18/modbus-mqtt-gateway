package modbus

import (
	"errors"
	"net"
	"testing"
	"time"
)

func startServer(t *testing.T, regs map[uint16]uint16) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go Serve(l, func(a uint16) (uint16, bool) { v, ok := regs[a]; return v, ok })
	return l.Addr().String()
}

func TestReadHoldingRegisters(t *testing.T) {
	addr := startServer(t, map[uint16]uint16{0: 215, 1: 0xFFF6, 2: 7})
	c := NewClient(addr, 1, time.Second)
	defer c.Close()
	got, err := c.ReadHoldingRegisters(0, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []uint16{215, 0xFFF6, 7}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("reg %d: got %d want %d", i, got[i], want[i])
		}
	}
}

func TestIllegalAddressIsException(t *testing.T) {
	addr := startServer(t, map[uint16]uint16{0: 1})
	c := NewClient(addr, 1, time.Second)
	defer c.Close()
	_, err := c.ReadHoldingRegisters(10, 1)
	var ex *Exception
	if !errors.As(err, &ex) || ex.Code != 0x02 {
		t.Fatalf("want exception 0x02, got %v", err)
	}
	// connection must still work after an exception
	if _, err := c.ReadHoldingRegisters(0, 1); err != nil {
		t.Fatalf("read after exception: %v", err)
	}
}

func TestQuantityValidation(t *testing.T) {
	c := NewClient("127.0.0.1:1", 1, time.Second)
	for _, q := range []uint16{0, 126} {
		if _, err := c.ReadHoldingRegisters(0, q); err == nil {
			t.Fatalf("quantity %d should fail", q)
		}
	}
}

func TestReconnectsAfterServerRestart(t *testing.T) {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := l.Addr().String()
	src := func(a uint16) (uint16, bool) { return 42, true }
	go Serve(l, src)
	c := NewClient(addr, 1, 500*time.Millisecond)
	defer c.Close()
	if _, err := c.ReadHoldingRegisters(0, 1); err != nil {
		t.Fatal(err)
	}
	l.Close()
	c.conn.Close() // simulate dropped link
	if _, err := c.ReadHoldingRegisters(0, 1); err == nil {
		t.Fatal("expected error while server is down")
	}
	l2, err := net.Listen("tcp", addr)
	if err != nil {
		t.Skip("port reuse not possible on this system")
	}
	defer l2.Close()
	go Serve(l2, src)
	if _, err := c.ReadHoldingRegisters(0, 1); err != nil {
		t.Fatalf("should reconnect: %v", err)
	}
}
