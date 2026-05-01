package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"rinha-2026/internal/app"
	"rinha-2026/internal/config"
)

func main() {
	cfg := config.Load()
	detector := &app.Detector{}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /fraud-score", detector.HandleFraudScore)

	addr := ":" + strconv.Itoa(cfg.Port)
	log.Printf("api listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
