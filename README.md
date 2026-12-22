# Groupie Tracker

A music artist directory built with the Go standard library. It reads four REST endpoints from a public API, joins them by artist ID, and serves searchable, paginated pages from memory. No framework, no dependencies outside the standard library, and no JavaScript.

**Live:** https://groupie-tracker-mu.vercel.app

![Demo of the site](docs/demo.gif)

## Features

- **Artist directory** of 52 artists, 18 per page, with pagination links that keep the current search query.
- **Search** across artist names, band members, creation dates, first album dates and concert locations, case-insensitive, with an HTML `<datalist>` giving autocomplete from the same data.
- **Artist pages** at `/artist?id=N` with band members, creation date, first album, and every concert location with its dates.
- **Custom error pages** with matching status codes: `400` for a missing or invalid artist id, `404` for unknown paths and unknown ids, `405` with an `Allow` header for non-GET requests on the main routes, and `500` when a template fails.
- **Stylesheet** served from `/static/style.css`.

## Screenshots

| Home | Artist page |
| :---: | :---: |
| ![Home page](docs/home.png) | ![Artist page](docs/artist.png) |

A 27-second recording of the site is in [docs/demo.mp4](docs/demo.mp4).

## How it works

- **One load, four endpoints, in parallel.** At start-up the app requests artists, locations, dates and relation concurrently with goroutines and a `sync.WaitGroup`, and combines any failures with `errors.Join`.
- **Joined by id, kept in memory.** Each endpoint's rows are indexed into a map, then joined into `map[int]Data`, so an artist page is a single map lookup. Location slugs are formatted once at load time: `los_angeles-usa` becomes `Los Angeles, USA`.
- **Served from RAM.** Every request after the first is answered from that in-memory cache; there is no upstream call per request.
- **Lazy, once per instance.** `app.Load()` builds the cache behind a `sync.Once` on the first request, so a cold start pays for the API only when someone asks for a page. A failed first attempt is retried on the next request instead of leaving the instance broken.
- **Buffered rendering.** Templates render into a `bytes.Buffer` before any header is written, so a template error cannot leave a half-written page behind a `200`.
- **Routing with Go 1.22 patterns.** `http.ServeMux` with `GET /{$}`, `GET /artist` and a catch-all `/` that produces the 404 and 405 pages.
- **Timeouts on the server.** Explicit `ReadTimeout`, `WriteTimeout` and `IdleTimeout`, plus a 10-second timeout on each outbound API request.

## HTTP routes

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Paginated artist directory and search |
| `GET` | `/?page=<n>` | Page `n` of the directory |
| `GET` | `/?q=<query>&page=<n>` | Filtered, paginated results |
| `GET` | `/artist?id=<id>` | Artist details, members, concert locations and dates |
| `GET` | `/static/*` | Stylesheet |
| `*` | anything else | Custom `404` page, or `405` for a wrong method on a real route |

## Project structure

```text
groupie-tracker/
├── api/
│   └── index.go           # Vercel serverless entrypoint (package handler, exports Handler)
├── app/
│   ├── api.go             # Data models, concurrent API fetching, ID joining, RAM cache
│   ├── handlers.go        # HTTP handlers, pagination logic, buffered rendering, error responder
│   ├── router.go          # Shared routes, lazy one-time loading, site handler
│   ├── search.go          # In-memory search engine, suggestion deduplication, location formatter
│   ├── assets.go          # go:embed of templates/ and static/, so the binary is self-contained
│   ├── static/
│   │   └── style.css
│   └── templates/
│       ├── index.html     # Directory, search bar with datalist autocomplete, pagination
│       ├── artist.html    # Artist profile, members, concert schedule
│       └── error.html     # Reusable error page
├── docs/                  # Demo recording and screenshots used by this README
├── main.go                # Local server: timeouts, PORT-aware listen address
├── vercel.json            # Vercel routing: every request goes to the api/index function
├── go.mod
└── README.md
```

## Run it locally

Go 1.22 or later.

```bash
git clone https://github.com/aliansary687-aa/Groupie-Tracker.git
cd Groupie-Tracker
go run .
```

Open http://127.0.0.1:8080. If that port is busy, pick another one: `PORT=9000 go run .`.

## Tests

```bash
go test ./...
```

The tests drive the serverless handler through `httptest` and cover the home page, search and pagination, the artist page, the `400`/`404`/`405` paths and the stylesheet. They read the live upstream API, so they skip instead of failing when it is unreachable.

## Deploy on Vercel

The same code runs as a Vercel serverless function: `api/index.go` exports `Handler` for the Go runtime and reuses package `app` exactly as `main.go` does, and `vercel.json` sends every path to that function.

```bash
vercel deploy --prod
```

Two details make that work:

- **Templates and static files are embedded** with `//go:embed` (`app/assets.go`). A serverless function has no reliable copy of the project directory next to its binary, so the assets ship inside it instead of being read from disk.
- **The data loads lazily, once per instance**, through `app.Load()`, so a cold start does not fetch anything until the first request arrives.

## The API

All data comes from `https://groupietrackers.01edu.ai/api/`:

| Endpoint | Contents |
| :--- | :--- |
| `/artists` | 52 artists: name, image, members, creation date, first album |
| `/locations` | concert locations per artist |
| `/dates` | concert dates per artist |
| `/relation` | locations mapped to their dates |

The app fetches all four once per instance and serves every page from the joined copy in memory.
