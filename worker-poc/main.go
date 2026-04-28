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

	src.SetDeadline(time.Now().Add(10 * time.Second))

	dst, err := net.DialTimeout("tcp", "localhost:9090", 2*time.Second)
	if err != nil {
		return
	}
	defer dst.Close()
	dst.SetDeadline(time.Now().Add(10 * time.Second))
	var wg sync.WaitGroup
	wg.Add(2)

	cp := func(target, source net.Conn) {
		defer wg.Done()
		buf := bufferPool.Get().([]byte)
		defer bufferPool.Put(buf)
		io.CopyBuffer(target, source, buf)
	}

	go cp(dst, src)
	go cp(src, dst)

	wg.Wait()
}
