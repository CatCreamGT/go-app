//go:build preview

// Jalankan di browser biasa: go run -tags preview .
package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("buka http://127.0.0.1:17999")
	log.Fatal(http.ListenAndServe("127.0.0.1:17999", newHandler()))
}
