package main

import (
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

func main() {
	target := "localhost:8080"
	targetTPS := 3000
	workerCount := 200

	var successCount uint64
	var errorCount uint64

	ticker := time.NewTicker(time.Second / time.Duration(targetTPS))
	defer ticker.Stop()

	fmt.Printf("[*] Spaming Proxy at %s\n", target)

	for i := 0; i < workerCount; i++ {
		go func() {
			for range ticker.C {
				conn, err := net.DialTimeout("tcp", target, 1*time.Second)
				if err != nil {
					atomic.AddUint64(&errorCount, 1)
					continue
				}

				conn.Write([]byte("HELLO PROXY"))

				// Optional: Read response
				// buf := make([]byte, 128)
				// conn.Read(buf)

				conn.Close()
				atomic.AddUint64(&successCount, 1)
			}
		}()
	}

	for {
		time.Sleep(1 * time.Second)
		success := atomic.SwapUint64(&successCount, 0)
		errs := atomic.SwapUint64(&errorCount, 0)
		fmt.Printf("TPS: %d | Errors: %d\n", success, errs)
	}
}
