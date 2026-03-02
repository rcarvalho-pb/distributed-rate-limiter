package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rcarvalho-pb/rate_limiter_traffic_shaper-go/internal/limiter"
	"github.com/rcarvalho-pb/rate_limiter_traffic_shaper-go/internal/middleware"
)

func main() {
	rl := limiter.NewLocalLimiter(10, 2, 5*time.Second, 5*time.Second)

	helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Requisição processada com sucesso"))
	})

	mux := http.NewServeMux()
	mux.Handle("/api/data", middleware.RateLimitMiddleware(rl, helloHandler))
	mux.Handle("/metrics", promhttp.Handler())

	fmt.Println("server rodando na porta :8080...")
	fmt.Println("Dica tente dar F5 rapidamente em http://localhost:8080/api/data")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
