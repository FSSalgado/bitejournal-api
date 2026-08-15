package main

import (
	"bitejournal-api/internal/config"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})
	cfg := config.Load()
	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: r,
	}
	go serve(server)
	waitForSignal(server)
}

func serve(server *http.Server) {
	if err := server.ListenAndServe(); err != nil {
		log.Println(err)
	}
}

func waitForSignal(server *http.Server) {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)
	<-signalChan
	log.Println("Received signal to terminate")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server.Shutdown(ctx)
}
