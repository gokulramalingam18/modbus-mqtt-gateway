package modbus

import (
	"encoding/binary"
	"io"
	"net"
)

// RegisterSource returns the value of one holding register, or false if the
// address does not exist (the server then answers "illegal data address").
type RegisterSource func(addr uint16) (uint16, bool)

// Serve answers Read Holding Registers requests on l until l is closed.
// It exists so the gateway can be tested and demoed without hardware.
func Serve(l net.Listener, src RegisterSource) {
	for {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		go handle(conn, src)
	}
}

func handle(conn net.Conn, src RegisterSource) {
	defer conn.Close()
	for {
		hdr := make([]byte, 7)
		if _, err := io.ReadFull(conn, hdr); err != nil {
			return
		}
		n := int(binary.BigEndian.Uint16(hdr[4:])) - 1
		if n < 1 || n > 256 {
			return
		}
		pdu := make([]byte, n)
		if _, err := io.ReadFull(conn, pdu); err != nil {
			return
		}
		resp := reply(hdr, pdu, src)
		if _, err := conn.Write(resp); err != nil {
			return
		}
	}
}

func reply(hdr, pdu []byte, src RegisterSource) []byte {
	exception := func(code byte) []byte {
		out := make([]byte, 9)
		copy(out, hdr[:4])
		binary.BigEndian.PutUint16(out[4:], 3)
		out[6] = hdr[6]
		out[7] = pdu[0] | 0x80
		out[8] = code
		return out
	}
	if pdu[0] != fnReadHolding || len(pdu) != 5 {
		return exception(0x01) // illegal function
	}
	start := binary.BigEndian.Uint16(pdu[1:])
	qty := binary.BigEndian.Uint16(pdu[3:])
	if qty == 0 || qty > maxQuantity {
		return exception(0x03) // illegal data value
	}
	data := make([]byte, 0, 2*int(qty))
	for i := uint16(0); i < qty; i++ {
		v, ok := src(start + i)
		if !ok {
			return exception(0x02) // illegal data address
		}
		data = binary.BigEndian.AppendUint16(data, v)
	}
	out := make([]byte, 9+len(data))
	copy(out, hdr[:4])
	binary.BigEndian.PutUint16(out[4:], uint16(3+len(data)))
	out[6] = hdr[6]
	out[7] = fnReadHolding
	out[8] = byte(len(data))
	copy(out[9:], data)
	return out
}
