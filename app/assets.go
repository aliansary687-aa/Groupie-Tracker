package app

import "embed"

// assets carries templates/ and static/ inside the binary. The app therefore
// never depends on the working directory: the same build renders the same pages
// from a laptop, from `go run .`, and from a Vercel function whose task root is
// somewhere else entirely.
//
//go:embed templates static
var assets embed.FS
