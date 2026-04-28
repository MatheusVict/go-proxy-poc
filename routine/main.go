package main

import (
	"io"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
	log.Println("Proxy TCP rodando na porta 8080...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Erro ao aceitar conexão: %v", err)
			continue
		}

		log.Printf("Nova conexão recebida de: %s", conn.RemoteAddr())

		go handleConnection(conn)
	}
}

func handleConnection(src net.Conn) {
	defer src.Close()

	dst, err := net.Dial("tcp", "localhost:9090")
	if err != nil {
		log.Printf("Erro ao conectar ao destino: %v", err)
		return
	}
	defer dst.Close()

	// Cria um canal para sincronizar o fechamento das duas vias de dados
	done := make(chan struct{}, 2)

	// Copia os dados do cliente para o destino
	go func() {
		io.Copy(dst, src)
		done <- struct{}{}
	}()

	// Copia os dados do destino para o cliente
	go func() {
		io.Copy(src, dst)
		done <- struct{}{}
	}()

	// Aguarda o término da transferência de um dos lados
	<-done
}
