package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

func main() {
	target, _ := url.Parse("https://api.telegram.org")
	proxy := httputil.NewSingleHostReverseProxy(target)
	origDirector := proxy.Director
	proxy.Director = func(r *http.Request) {
		origDirector(r)
		r.Host = target.Host
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	log.Printf("tg-gateway listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, proxy))
}
