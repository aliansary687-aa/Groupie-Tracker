package app

import (
	"io/fs"
	"log"
	"net/http"
	"sync"
)

var (
	loadOnce sync.Once
	loadMu   sync.Mutex
	instance *Application
	loadErr  error
)

// Load returns the process-wide Application, initialising it on first use.
//
// The first call does the network work; every later call returns the cached
// value, so each function instance fetches the API once rather than per
// request. A failed initialisation is not cached: if the upstream API is down
// during a cold start, the next request retries instead of the instance staying
// broken for its whole lifetime.
func Load() (*Application, error) {
	loadOnce.Do(func() {
		loadMu.Lock()
		instance, loadErr = initData()
		loadMu.Unlock()
	})

	loadMu.Lock()
	defer loadMu.Unlock()
	if instance == nil {
		instance, loadErr = initData()
	}
	if instance == nil {
		return nil, loadErr
	}
	return instance, nil
}

// Handler returns the site handler. Building it is cheap and does no I/O: the
// data and templates load lazily, on the first request that reaches Load.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		application, err := Load()
		if err != nil {
			log.Printf("ERROR: application initialisation failed: %v", err)
			http.Error(w, "Service temporarily unavailable.", http.StatusServiceUnavailable)
			return
		}
		application.Router.ServeHTTP(w, r)
	})
}

// newRouter wires the routes shared by the local server (main.go) and the
// Vercel function (api/index.go): one mux, one set of handlers, identical
// behaviour on both.
func newRouter(s *Application) http.Handler {
	mux := http.NewServeMux()

	staticFS, err := fs.Sub(assets, "static")
	if err != nil {
		// Only reachable if the embedded tree changes shape. Serve the pages
		// without CSS rather than failing every request.
		log.Printf("ERROR: embedded static files unavailable: %v", err)
	} else {
		fileServer := http.FileServer(http.FS(staticFS))
		mux.Handle("/static/", http.StripPrefix("/static/", fileServer))
	}

	mux.HandleFunc("GET /{$}", s.homeHandler)
	mux.HandleFunc("GET /artist", s.artistsHandler)
	mux.HandleFunc("/", s.notFoundHandler)

	return mux
}
