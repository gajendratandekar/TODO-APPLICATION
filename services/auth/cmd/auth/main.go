// Command auth runs the auth service.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gajendratandekar/fde-todo-app/services/auth/transport"
)

func main() {
	addr := os.Getenv("AUTH_ADDR")
	if addr == "" {
		addr = ":8081"
	}

	server := &http.Server{
		Addr:    addr,
		Handler: transport.NewHandler(),
		// Stops a slow client from holding a connection open forever.
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("auth service listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
