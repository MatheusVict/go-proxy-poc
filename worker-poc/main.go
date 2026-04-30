package main

import (
	"context"
	"io"
	"log"
	"net"
	"sync"
	"syscall"
	"time"
)

var bufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 32*1024)
	},
}

func main() {
	lc := net.ListenConfig{
		Control: func(network, address string, c syscall.RawConn) error {
			var err error
			c.Control(func(fd uintptr) {
				err = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
				if err != nil {
					return
				}

				err = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
			})
			return err
		},
	}

	listener, err := lc.Listen(context.Background(), "tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("proxy running at 8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go tunnel(conn)
	}
}

func tunnel(src net.Conn) {
	defer src.Close()

	clientAddr := src.RemoteAddr().String()
	log.Printf("[+] New Connection from: %s", clientAddr)
	defer log.Printf("[-] Connection closed for: %s", clientAddr)

	src.SetDeadline(time.Now().Add(10 * time.Second))

	dst, err := net.DialTimeout("tcp", "localhost:9090", 2*time.Second)
	if err != nil {
		log.Printf("[!] Failed to dial backend for %s: %v", clientAddr, err)
		return
	}
	defer dst.Close()
	log.Printf("[*] Proxying: %s <-> %s", clientAddr, dst.RemoteAddr().String())

	dst.SetDeadline(time.Now().Add(10 * time.Second))
	var wg sync.WaitGroup
	wg.Add(2)

	cp := func(target, source net.Conn, direction string) {
		defer wg.Done()
		buf := bufferPool.Get().([]byte)
		defer bufferPool.Put(buf)

		bytesCopied, err := io.CopyBuffer(target, source, buf)
		if err != nil && err != io.EOF {
			log.Printf("[~] Stream error (%s): %v", direction, err)
		} else {

			log.Printf("[i] Stream finished (%s): %d bytes transferred", direction, bytesCopied)
		}
	}

	go cp(dst, src, "client -> backend")
	go cp(src, dst, "backend -> client")

	wg.Wait()
}
