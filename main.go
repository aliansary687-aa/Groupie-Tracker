package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"groupie-tracker/app"
)

func main() {
	log.Println("INFO: Fetching API Data and Parsing Templates...")
	application, err := app.Load()
	if err != nil {
		log.Fatalf("CRITICAL: Startup failed: %v", err)
	}
	log.Println("INFO: Data Loaded Successfully! All Data Cached in RAM.")

	// Vercel's Go runtime starts the server with PORT set and expects it to
	// listen on it; locally the server keeps its usual 127.0.0.1:8080.
	addr := "127.0.0.1:8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	server := &http.Server{
		Addr:         addr,
		Handler:      application.Router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("INFO: Server is running on http://%s", addr)
	err = server.ListenAndServe()
	if err != nil {
		log.Fatalf("CRITICAL: Server crashed: %v", err)
	}
}
