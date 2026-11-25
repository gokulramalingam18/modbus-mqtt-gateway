// Command sensorsim is a simulated Modbus TCP temperature sensor (register 0, 0.1 C units).
package main

import (
	"flag"
	"log"
	"math"
	"net"
	"time"

	"github.com/gokulramalingam/modbus-mqtt-gateway/internal/modbus"
)

func main() {
	addr := flag.String("listen", "127.0.0.1:5020", "listen address")
	flag.Parse()
	l, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	log.Printf("sensor simulator listening on %s", l.Addr())
	modbus.Serve(l, func(a uint16) (uint16, bool) {
		if a != 0 {
			return 0, false
		}
		c := 20 + 5*math.Sin(time.Since(start).Seconds()/30) // 15..25 C
		return uint16(int16(math.Round(c * 10))), true
	})
}
