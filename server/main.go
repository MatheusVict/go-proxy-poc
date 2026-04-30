package main

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"time"
)

func main() {
	l, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Backend destination running at 9090")

	var requestCount uint64
	go func() {
		for {
			time.Sleep(time.Second)
			current := atomic.SwapUint64(&requestCount, 0)
			if current > 0 {
				log.Printf("[i] Backend handled %d requests in the last second", current)
			}
		}
	}()

	for {
		c, err := l.Accept()
		if err != nil {
			continue
		}

		atomic.AddUint64(&requestCount, 1)

		go func(conn net.Conn) {
			defer conn.Close()
			fmt.Fprintln(conn, "message received from destiny")
		}(c)
	}
}
