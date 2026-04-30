package main

import (
	"fmt"
	"io"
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
	log.Println("Backend escutando em :9090 – ecoa e imprime as mensagens")

	var requestCount uint64
	go func() {
		for {
			time.Sleep(time.Second)
			current := atomic.SwapUint64(&requestCount, 0)
			if current > 0 {
				log.Printf("[i] Backend processou %d requisições no último segundo", current)
			}
		}
	}()

	for {
		conn, err := l.Accept()
		if err != nil {
			continue
		}
		atomic.AddUint64(&requestCount, 1)

		go func(c net.Conn) {
			defer c.Close()

			// Lê tudo o que chegar até o cliente/proxy fechar o lado de escrita
			data, err := io.ReadAll(c)
			if err != nil {
				log.Printf("Erro ao ler do proxy: %v", err)
				return
			}

			// Imprime no terminal do servidor
			fmt.Printf("Recebido: %s\n", string(data))

			// Ecoa de volta os mesmos dados
			if _, err := c.Write(data); err != nil {
				log.Printf("Erro ao ecoar: %v", err)
			}
		}(conn)
	}
}
