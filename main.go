package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const telegramAPI = "https://api.telegram.org"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/{token}/{method}", proxy)

	port := strings.TrimSpace(getEnv("PORT", "8080"))
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("tg-gateway listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

var client = &http.Client{Timeout: 65 * time.Second}

func proxy(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	method := r.PathValue("method")
	if token == "" || method == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	upstream := telegramAPI + "/bot" + token + "/" + method
	req, err := http.NewRequestWithContext(r.Context(), r.Method, upstream+"?"+r.URL.RawQuery, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if ct := r.Header.Get("Content-Type"); ct != "" {
		req.Header.Set("Content-Type", ct)
	}

	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
	log.Printf("%s %s -> %d", r.Method, method, resp.StatusCode)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
