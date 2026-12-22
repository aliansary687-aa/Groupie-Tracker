// Package handler is the entrypoint the Vercel Go runtime compiles into a
// serverless function: every request routed to /api/index is handed to
// Handler. The routing, handlers, templates and data cache are the same code
// the local server uses (package app) - nothing is duplicated here.
package handler

import (
	"net/http"

	"groupie-tracker/app"
)

// site is built once per function instance. It does no I/O: the API data and
// templates load lazily on the first request, so a cold start stays cheap and
// an instance that never gets traffic never fetches anything.
var site = app.Handler()

// Handler serves the whole Groupie Tracker site from the function.
func Handler(w http.ResponseWriter, r *http.Request) {
	site.ServeHTTP(w, r)
}
