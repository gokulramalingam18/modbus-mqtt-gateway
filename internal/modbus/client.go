// Package modbus implements the small part of Modbus TCP needed here:
// function 0x03 (Read Holding Registers), client and a tiny server for tests.
package modbus

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

const (
	fnReadHolding = 0x03
	maxQuantity   = 125 // Modbus limit for function 0x03
)

// Client is a Modbus TCP client. It is not safe for concurrent use.
type Client struct {
	addr    string
	unitID  byte
	timeout time.Duration
	conn    net.Conn
	txID    uint16
}

func NewClient(addr string, unitID byte, timeout time.Duration) *Client {
	return &Client{addr: addr, unitID: unitID, timeout: timeout}
}

func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	err := c.conn.Close()
	c.conn = nil
	return err
}

// ReadHoldingRegisters reads qty registers starting at start.
// On any I/O error the connection is dropped, so the next call reconnects.
func (c *Client) ReadHoldingRegisters(start, qty uint16) ([]uint16, error) {
	if qty == 0 || qty > maxQuantity {
		return nil, fmt.Errorf("modbus: quantity %d out of range 1..%d", qty, maxQuantity)
	}
	if c.conn == nil {
		conn, err := net.DialTimeout("tcp", c.addr, c.timeout)
		if err != nil {
			return nil, err
		}
		c.conn = conn
	}
	regs, err := c.roundTrip(start, qty)
	if err != nil {
		var mbErr *Exception
		if !errors.As(err, &mbErr) { // protocol exceptions keep the connection healthy
			c.Close()
		}
		return nil, err
	}
	return regs, nil
}

// Exception is a Modbus exception response from the device.
type Exception struct{ Code byte }

func (e *Exception) Error() string { return fmt.Sprintf("modbus: exception code 0x%02x", e.Code) }

func (c *Client) roundTrip(start, qty uint16) ([]uint16, error) {
	c.txID++
	req := make([]byte, 12)
	binary.BigEndian.PutUint16(req[0:], c.txID) // transaction id
	binary.BigEndian.PutUint16(req[2:], 0)      // protocol id
	binary.BigEndian.PutUint16(req[4:], 6)      // length: unit + fn + 4 bytes
	req[6] = c.unitID                           // unit id
	req[7] = fnReadHolding                      // function code
	binary.BigEndian.PutUint16(req[8:], start)  // first register
	binary.BigEndian.PutUint16(req[10:], qty)   // number of registers
	c.conn.SetDeadline(time.Now().Add(c.timeout))
	if _, err := c.conn.Write(req); err != nil {
		return nil, err
	}
	hdr := make([]byte, 7)
	if _, err := io.ReadFull(c.conn, hdr); err != nil {
		return nil, err
	}
	if tx := binary.BigEndian.Uint16(hdr[0:]); tx != c.txID {
		return nil, fmt.Errorf("modbus: transaction id mismatch: got %d want %d", tx, c.txID)
	}
	n := int(binary.BigEndian.Uint16(hdr[4:])) - 1 // bytes after the unit id
	if n < 2 || n > 256 {
		return nil, fmt.Errorf("modbus: bad length %d", n)
	}
	pdu := make([]byte, n)
	if _, err := io.ReadFull(c.conn, pdu); err != nil {
		return nil, err
	}
	if pdu[0] == fnReadHolding|0x80 {
		return nil, &Exception{Code: pdu[1]}
	}
	if pdu[0] != fnReadHolding {
		return nil, fmt.Errorf("modbus: unexpected function 0x%02x", pdu[0])
	}
	if int(pdu[1]) != int(qty)*2 || len(pdu) != 2+int(pdu[1]) {
		return nil, fmt.Errorf("modbus: unexpected byte count %d for %d registers", pdu[1], qty)
	}
	regs := make([]uint16, qty)
	for i := range regs {
		regs[i] = binary.BigEndian.Uint16(pdu[2+2*i:])
	}
	return regs, nil
}
