// Command todo starts the todo service.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gajendratandekar/fde-todo-app/services/todo/transport"
)

func main() {
	addr := os.Getenv("TODO_ADDR")
	if addr == "" {
		addr = ":8082"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           transport.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("todo service listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
