package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	log.Println("INFO: Fetching API Data and Parsing Templates...")
	app, err := initData()
	if err != nil {
		log.Fatalf("CRITICAL: Startup failed: %v", err)
	}
	log.Println("INFO: Data Loaded Successfully! All Data Cached in RAM.")

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("GET /{$}", app.homeHandler)
	mux.HandleFunc("GET /artist", app.artistsHandler)
	mux.HandleFunc("/", app.notFoundHandler)

	server := &http.Server{
		Addr:         "127.0.0.1:8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("INFO: Server is running on http://127.0.0.1:8080")
	err = server.ListenAndServe()
	if err != nil {
		log.Fatalf("CRITICAL: Server crashed: %v", err)
	}
}
