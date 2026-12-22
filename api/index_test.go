package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"groupie-tracker/app"
)

// The site renders data fetched from the live upstream API, so these tests need
// the network. Offline, they skip instead of failing.
func requireData(t *testing.T) {
	t.Helper()
	if _, err := app.Load(); err != nil {
		t.Skipf("upstream API unavailable: %v", err)
	}
}

func get(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	Handler(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHomePage(t *testing.T) {
	requireData(t)

	rec := get("/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{"Groupie Tracker", "/static/style.css", "/artist?id="} {
		if !strings.Contains(body, want) {
			t.Errorf("home page is missing %q", want)
		}
	}
}

// Link previews (LinkedIn, Slack, X) read these; without them they fall back to
// the first artist image on the page.
func TestHomePageSocialPreview(t *testing.T) {
	requireData(t)

	body := get("/").Body.String()
	for _, want := range []string{
		`property="og:title"`,
		`property="og:description"`,
		`property="og:url" content="https://groupie-tracker-mu.vercel.app/"`,
		`property="og:image" content="https://groupie-tracker-mu.vercel.app/static/preview.png"`,
		`property="og:type" content="website"`,
		`name="twitter:card" content="summary_large_image"`,
		`name="twitter:image" content="https://groupie-tracker-mu.vercel.app/static/preview.png"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home page is missing %s", want)
		}
	}
}

func TestHomePageSearchAndPagination(t *testing.T) {
	requireData(t)

	page2 := get("/?page=2")
	if page2.Code != http.StatusOK {
		t.Fatalf("page 2 status = %d, want 200", page2.Code)
	}
	if !strings.Contains(page2.Body.String(), `page=1`) {
		t.Error("page 2 has no link back to page 1")
	}

	search := get("/?q=queen")
	if search.Code != http.StatusOK {
		t.Fatalf("search status = %d, want 200", search.Code)
	}
	body := search.Body.String()
	if !strings.Contains(body, "result(s) for") || !strings.Contains(strings.ToLower(body), "queen") {
		t.Error("search results page does not show the query or its results")
	}
}

func TestArtistPage(t *testing.T) {
	requireData(t)

	rec := get("/artist?id=1")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Creation Date", "First Album", "Members"} {
		if !strings.Contains(body, want) {
			t.Errorf("artist page is missing %q", want)
		}
	}
}

func TestArtistPageErrors(t *testing.T) {
	requireData(t)

	cases := []struct {
		path string
		code int
	}{
		{"/artist?id=99999", http.StatusNotFound},
		{"/artist", http.StatusBadRequest},
		{"/artist?id=abc", http.StatusBadRequest},
	}
	for _, tc := range cases {
		rec := get(tc.path)
		if rec.Code != tc.code {
			t.Errorf("%s: status = %d, want %d", tc.path, rec.Code, tc.code)
			continue
		}
		if !strings.Contains(rec.Body.String(), "error-code") {
			t.Errorf("%s: custom error page not rendered", tc.path)
		}
	}
}

func TestNotFound(t *testing.T) {
	requireData(t)

	rec := get("/no-such-page")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "error-code") {
		t.Error("custom 404 page not rendered")
	}
}

func TestMethodNotAllowed(t *testing.T) {
	requireData(t)

	rec := httptest.NewRecorder()
	Handler(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
		t.Errorf("Allow = %q, want GET", allow)
	}
}

func TestStaticAsset(t *testing.T) {
	rec := get("/static/style.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("Content-Type = %q, want text/css", ct)
	}
	if !strings.Contains(rec.Body.String(), "color-scheme") {
		t.Error("style.css body does not look like the real stylesheet")
	}
}
