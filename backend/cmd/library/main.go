package main

import (
	"hermes/internal/api"
	"hermes/internal/database"
	"log"
	"net/http"
	"os"
	"time"
)

// main opens the specified SQLite database, registers library routes and listens on all interfaces at port 8099. This server has no authentication.
func main() {
	if len(os.Args) != 2 {
		log.Fatal("Usage: hermes-library <database-file>")
	}

	db, err := database.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	mux := http.NewServeMux()

	handler := api.New(db)
	handler.Register(mux)

	server := &http.Server{
		Addr:              "0.0.0.0:8099",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("HERMES LIBRARY SERVER v0.3.0")
	log.Printf("Database: %s", os.Args[1])
	log.Println("Listening on port 8099")

	log.Fatal(server.ListenAndServe())
}
