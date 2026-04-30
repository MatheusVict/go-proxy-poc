package main

import (
	"errors"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	listenAddr      = ":8080"
	backendAddr     = "localhost:9090"
	maxConns        = 400 // Ajuste conforme ulimit -n (ex: 1024 -> 400)
	connTimeout     = 2 * time.Second
	idleTimeout     = 2 * time.Minute // Conexões inativas são fechadas após esse tempo
	semaAcquireWait = 1 * time.Second
)

var (
	sem     = make(chan struct{}, maxConns)
	bufPool = sync.Pool{
		New: func() interface{} {
			return make([]byte, 32*1024) // buffer de 32KB
		},
	}
)

// isNormalCloseErr ignora erros esperados durante o encerramento da conexão.
func isNormalCloseErr(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
		return true
	}
	return strings.Contains(err.Error(), "use of closed network connection")
}

func main() {
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("Erro ao escutar em %s: %v", listenAddr, err)
	}
	defer listener.Close()
	log.Printf("Proxy iniciado: %s -> %s (max %d conexões)", listenAddr, backendAddr, maxConns)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Erro no Accept: %v", err)
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(clientConn net.Conn) {
	defer clientConn.Close()

	// 1. Adquire semáforo
	select {
	case sem <- struct{}{}:
		defer func() { <-sem }()
	case <-time.After(semaAcquireWait):
		clientConn.Close()
		return
	}

	// 2. Conecta ao backend (substituir por lookup HTTP se necessário)
	backendConn, err := net.DialTimeout("tcp", backendAddr, connTimeout)
	if err != nil {
		log.Printf("Falha ao conectar a %s: %v", backendAddr, err)
		return
	}
	defer backendConn.Close()

	// 3. Define deadlines iniciais
	clientConn.SetDeadline(time.Now().Add(idleTimeout))
	backendConn.SetDeadline(time.Now().Add(idleTimeout))

	// 4. Cópia bidirecional com buffer reaproveitado
	var wg sync.WaitGroup
	wg.Add(2)

	// cliente -> backend
	go func() {
		defer wg.Done()
		buf := bufPool.Get().([]byte)
		defer bufPool.Put(buf)
		if _, err := io.CopyBuffer(backendConn, clientConn, buf); err != nil && !isNormalCloseErr(err) {
			log.Printf("erro cliente->backend: %v", err)
		}
		// Fecha ambos para sinalizar o fim para a outra goroutine
		clientConn.Close()
		backendConn.Close()
	}()

	// backend -> cliente
	go func() {
		defer wg.Done()
		buf := bufPool.Get().([]byte)
		defer bufPool.Put(buf)
		if _, err := io.CopyBuffer(clientConn, backendConn, buf); err != nil && !isNormalCloseErr(err) {
			log.Printf("erro backend->cliente: %v", err)
		}
		clientConn.Close()
		backendConn.Close()
	}()

	wg.Wait()
}
