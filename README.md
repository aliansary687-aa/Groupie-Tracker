# Groupie Tracker

A server-side rendered web application built entirely with the **Go standard library** (`net/http`, `html/template`) that consumes a live REST API to explore music artists, band members, album timelines, and worldwide concert schedules.

---

## Features

- **Concurrent API Aggregation:** Fetches four REST endpoints (`/artists`, `/locations`, `/dates`, `/relation`) concurrently at startup using goroutines, `sync.WaitGroup`, and `errors.Join`.
- **In-Memory Caching & ID-Based Indexing:** Joins all API entities safely by artist ID into an in-memory `map[int]Data` for O(1) detail lookups, pre-formats concert location labels at startup, and serves all requests directly from RAM with zero external API latency.
- **Full-Text Search & Autocomplete (Zero JavaScript):** Case-insensitive server-side search across artist names, band members, concert locations, creation dates, and first album dates, powered by pre-computed HTML5 `<datalist>` suggestions.
- **Server-Side Pagination:** Paginates artists cleanly (18 per page) with URL-encoded query preservation (`/?q=...&page=...`) across both full listings and filtered search results.
- **Buffered Template Rendering:** Executes HTML templates into a `bytes.Buffer` before writing HTTP headers and response bodies to prevent partial or corrupted output on render errors.
- **Custom Error Pages & Strict HTTP Semantics:** Renders a unified dark-themed `error.html` page with accurate HTTP status codes (`400 Bad Request`, `404 Not Found`, `405 Method Not Allowed` with `Allow` header, and `500 Internal Server Error`).
- **Hardened HTTP Server:** Configures explicit `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` on `http.Server`, alongside a 10-second timeout on outbound API requests.

---

## Architecture & Engineering Highlights

| Concern | Implementation |
| :--- | :--- |
| **HTTP Routing** | Go 1.22+ `http.ServeMux` method and exact-path routing (`GET /{$}`, `GET /artist`, catch-all `/`) |
| **Concurrency** | 4 parallel `fetchData` goroutines synchronized via `sync.WaitGroup` and combined with `errors.Join` |
| **Data Integrity** | ID-based map joining across endpoints and startup pre-formatting of location slugs (`los_angeles-usa` -> `Los Angeles, USA`) |
| **Pagination & Search** | In-memory slice filtering, bounds-checked pagination, and query-preserving links built with `net/url` |
| **Error Resilience** | Centralized `renderError` helper using `http.StatusText` with automatic fallback to `http.Error` |
| **Zero Dependencies** | Built strictly on the Go standard library, semantic HTML5, and pure CSS3 |

---

## Project Structure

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
│   │   └── style.css      # Dark theme styling, CSS Grid layouts, search bar, pagination, and error views
│   └── templates/
│       ├── index.html     # Artist directory, search bar with datalist autocomplete, and pagination
│       ├── artist.html    # Artist profile, band members, and formatted concert schedule
│       └── error.html     # Reusable custom HTTP error page
├── main.go                # Local server: timeouts, PORT-aware listen address
├── vercel.json            # Vercel routing: every request goes to the api/index function
├── go.mod                 # Go module definition
└── README.md              # Project documentation
```

---

## Getting Started

### Prerequisites

- **Go 1.22** or later

### Run Locally

1. Clone the repository:
   ```bash
   git clone [https://github.com/aliansary687-aa/groupie-tracker.git](https://github.com/aliansary687-aa/groupie-tracker.git)
   cd groupie-tracker
   ```

2. Start the server:
   ```bash
   go run .
   ```

3. Open your browser and navigate to:
   ```text
   [http://127.0.0.1:8080](http://127.0.0.1:8080)
   ```

---

## Deploy on Vercel

The same code runs as a Vercel serverless function. `api/index.go` exports `Handler` for the Go runtime and reuses `app` exactly as the local server does; `vercel.json` sends every path to that function.

```bash
vercel deploy --prod
```

Two details make that work:

- **Templates and static files are embedded** with `//go:embed` (`app/assets.go`). A serverless function has no reliable copy of the project directory next to the binary, so the assets ship inside it instead of being read from disk.
- **Data loads lazily, once per instance.** `app.Load()` uses `sync.Once`, so a cold start pays for the four API calls only when the first request arrives, and every later request reads the in-memory cache.

---

## HTTP Routes

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Renders paginated artist directory and search interface |
| `GET` | `/?page=<n>` | Navigates to page `n` of artists |
| `GET` | `/?q=<query>&page=<n>` | Filters artists across all fields with paginated results |
| `GET` | `/artist?id=<id>` | Renders artist details, members, and concert locations/dates |
| `GET` | `/static/*` | Serves static CSS assets |
| `*` | Unmatched route or method | Renders custom `404 Not Found` or `405 Method Not Allowed` error page |

---

## Tech Stack

- **Backend:** Go Standard Library (`net/http`, `net/url`, `html/template`, `encoding/json`, `sync`, `errors`, `bytes`, `strings`, `strconv`, `unicode`, `time`)
- **Frontend:** Semantic HTML5, CSS3 (Grid, Flexbox)