package main

import (
	"fmt"
	"net"
)

func main() {
	l, _ := net.Listen("tcp", ":9090")
	for {
		c, _ := l.Accept()
		fmt.Fprintln(c, "message received from destiny")
		c.Close()
	}
}
