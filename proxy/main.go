// Command proxy runs Tesla's vehicle-command signing proxy behind Fly's HTTPS edge.
//
// Fly ends public TLS with its own *.fly.dev certificate and sends plain HTTP to PORT (8080).
// Every request except /health must carry the X-Proxy-Secret header, so only the gateway can
// use this proxy. Tesla's own tesla-http-proxy has no client check, and Tesla warns that an
// open proxy can get its IP rate limited.
//
// Env (Fly secrets): TESLA_PRIVATE_KEY (PEM of the Tesla app private key), PROXY_SECRET.
package main

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/teslamotors/vehicle-command/pkg/protocol"
	"github.com/teslamotors/vehicle-command/pkg/proxy"
)

const cacheSize = 10000 // vehicle sessions, as in tesla-http-proxy

func loadKey(pem string) (protocol.ECDHPrivateKey, error) {
	f, err := os.CreateTemp("", "fleet-key-*.pem")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(pem); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return protocol.LoadPrivateKey(f.Name())
}

func main() {
	pem := os.Getenv("TESLA_PRIVATE_KEY")
	secret := os.Getenv("PROXY_SECRET")
	if pem == "" || len(secret) < 32 {
		log.Fatal("set the Fly secrets TESLA_PRIVATE_KEY (PEM) and PROXY_SECRET (32 characters or more)")
	}
	os.Unsetenv("TESLA_PRIVATE_KEY")
	skey, err := loadKey(pem)
	if err != nil {
		log.Fatalf("TESLA_PRIVATE_KEY is not a valid P-256 private key: %v", err)
	}
	p, err := proxy.New(context.Background(), skey, cacheSize)
	if err != nil {
		log.Fatalf("proxy: %v", err)
	}
	p.Timeout = 20 * time.Second

	want := []byte(secret)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			got := []byte(r.Header.Get("X-Proxy-Secret"))
			if subtle.ConstantTimeCompare(got, want) != 1 {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			r.Header.Del("X-Proxy-Secret")
		}
		p.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{Addr: ":" + port, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("signing proxy listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
