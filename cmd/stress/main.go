package main

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	const (
		concurrency = 50     // 50 usuários simultâneos
		requests    = 100000 // total de requisições
		url         = "http://localhost:8080/api/data"
	)

	var allowed, blocked, errors int64
	var wg sync.WaitGroup
	start := time.Now()

	fmt.Printf("Iniciando Stress Test: %d requisições com %d workers...\n", requests, concurrency)

	sem := make(chan struct{}, concurrency)
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{} // Limita a concorrência de rede
			defer func() { <-sem }()

			resp, err := http.Get(url)
			if err != nil {
				atomic.AddInt64(&errors, 1)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				atomic.AddInt64(&allowed, 1)
			} else if resp.StatusCode == http.StatusTooManyRequests {
				atomic.AddInt64(&blocked, 1)
			}
		}()
	}

	wg.Wait()
	duration := time.Since(start)

	fmt.Println("\n--- Resultado do Stress Test ---")
	fmt.Printf("Tempo Total:   %v\n", duration)
	fmt.Printf("Sucesso (200): %d\n", allowed)
	fmt.Printf("Barrados (429):%d\n", blocked)
	fmt.Printf("Erros:         %d\n", errors)
	fmt.Printf("Requests/seg:  %.2f\n", float64(requests)/duration.Seconds())
}
