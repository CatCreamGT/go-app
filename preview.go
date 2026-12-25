//go:build preview

// Jalankan di browser biasa: go run -tags preview .
package main

import (
	"log"
	"net/http"

	"rolive/internal/server"
)

func main() {
	const addr = "127.0.0.1:17999"
	log.Println("buka http://" + addr)
	log.Fatal(http.ListenAndServe(addr, server.Guard(addr, newHandler("http://"+addr, nil))))
}
