package main

import (
	"bytes"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const artistsPerPage = 18

type PageLink struct {
	Number int
	URL    string
	Active bool
}

type HomePageData struct {
	Artists      []Artist
	Query        string
	Suggestions  []Suggestion
	CurrentPage  int
	TotalPages   int
	TotalResults int
	HasPrev      bool
	PrevURL      string
	HasNext      bool
	NextURL      string
	Pages        []PageLink
}

type ErrorPageData struct {
	Code    int
	Title   string
	Message string
}

func buildPageURL(query string, page int) string {
	params := url.Values{}
	if query != "" {
		params.Set("q", query)
	}
	params.Set("page", strconv.Itoa(page))
	return "/?" + params.Encode()
}

func (s *Application) renderError(w http.ResponseWriter, status int, message string) {
	data := ErrorPageData{
		Code:    status,
		Title:   http.StatusText(status),
		Message: message,
	}

	var buf bytes.Buffer
	err := s.Tmpl.ExecuteTemplate(&buf, "error.html", data)
	if err != nil {
		log.Printf("ERROR: Failed to execute template 'error.html': %v", err)
		http.Error(w, message, status)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err = buf.WriteTo(w)
	if err != nil {
		log.Printf("ERROR: Failed to write error response to client: %v", err)
	}
}

func (s *Application) homeHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	filteredArtists := s.filterArtists(query)

	totalResults := len(filteredArtists)
	totalPages := (totalResults + artistsPerPage - 1) / artistsPerPage
	if totalPages < 1 {
		totalPages = 1
	}

	page := 1
	if pageParam := r.URL.Query().Get("page"); pageParam != "" {
		if parsedPage, err := strconv.Atoi(pageParam); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * artistsPerPage
	end := start + artistsPerPage
	if start > totalResults {
		start = totalResults
	}
	if end > totalResults {
		end = totalResults
	}

	pages := make([]PageLink, 0, totalPages)
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, PageLink{
			Number: i,
			URL:    buildPageURL(query, i),
			Active: i == page,
		})
	}

	pageData := HomePageData{
		Artists:      filteredArtists[start:end],
		Query:        query,
		Suggestions:  s.Suggestions,
		CurrentPage:  page,
		TotalPages:   totalPages,
		TotalResults: totalResults,
		HasPrev:      page > 1,
		PrevURL:      buildPageURL(query, page-1),
		HasNext:      page < totalPages,
		NextURL:      buildPageURL(query, page+1),
		Pages:        pages,
	}

	var buf bytes.Buffer
	err := s.Tmpl.ExecuteTemplate(&buf, "index.html", pageData)
	if err != nil {
		log.Printf("ERROR: Failed to execute template 'index.html': %v", err)
		s.renderError(w, http.StatusInternalServerError, "Something went wrong while loading the page.")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err = buf.WriteTo(w)
	if err != nil {
		log.Printf("ERROR: Failed to write response to client: %v", err)
	}
}

func (s *Application) artistsHandler(w http.ResponseWriter, r *http.Request) {
	artistId := r.URL.Query().Get("id")
	if artistId == "" {
		s.renderError(w, http.StatusBadRequest, "Please provide an artist ID.")
		return
	}

	artistIdNum, err := strconv.Atoi(artistId)
	if err != nil {
		s.renderError(w, http.StatusBadRequest, "Invalid artist ID. Must be a number.")
		return
	}

	artistData, isFound := s.ArtistsMap[artistIdNum]
	if !isFound {
		s.renderError(w, http.StatusNotFound, "No artist found for this ID.")
		return
	}

	var buf bytes.Buffer
	err = s.Tmpl.ExecuteTemplate(&buf, "artist.html", artistData)
	if err != nil {
		log.Printf("ERROR: Failed to execute template 'artist.html': %v", err)
		s.renderError(w, http.StatusInternalServerError, "Something went wrong while loading artist details.")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err = buf.WriteTo(w)
	if err != nil {
		log.Printf("ERROR: Failed to write response to client: %v", err)
	}
}

func (s *Application) notFoundHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/artist" {
		w.Header().Set("Allow", http.MethodGet)
		s.renderError(w, http.StatusMethodNotAllowed, "This HTTP method is not allowed for this route.")
		return
	}
	s.renderError(w, http.StatusNotFound, "The page you are looking for does not exist.")
}
