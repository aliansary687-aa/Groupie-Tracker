package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"sync"
	"time"
)

type Artist struct {
	Id           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type LocationsItem struct {
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

type LocationsResponse struct {
	Index []LocationsItem `json:"index"`
}

type DatesItem struct {
	Id    int      `json:"id"`
	Dates []string `json:"dates"`
}

type DatesResponse struct {
	Index []DatesItem `json:"index"`
}

type RelationItem struct {
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type RelationsResponse struct {
	Index []RelationItem `json:"index"`
}

type Data struct {
	ArtistInfo    Artist
	DatesInfo     DatesItem
	LocationsInfo LocationsItem
	RelationInfo  RelationItem
}

type Application struct {
	Artists     []Artist
	ArtistsMap  map[int]Data
	Suggestions []Suggestion
	Tmpl        *template.Template
	Router      http.Handler
}

const baseURL = "https://groupietrackers.01edu.ai/api/"

// initData parses the embedded templates and loads the four upstream endpoints
// concurrently. It runs once per process, on the first request (see Load), so a
// cold start pays for the data only when someone actually asks for a page.
func initData() (*Application, error) {
	var (
		artists                []Artist
		locations              LocationsResponse
		dates                  DatesResponse
		relation               RelationsResponse
		wg                     sync.WaitGroup
		err1, err2, err3, err4 error
	)

	tmpl, err := template.ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	wg.Add(4)
	go func() {
		defer wg.Done()
		err1 = fetchData(baseURL+"artists", &artists)
	}()
	go func() {
		defer wg.Done()
		err2 = fetchData(baseURL+"dates", &dates)
	}()
	go func() {
		defer wg.Done()
		err3 = fetchData(baseURL+"locations", &locations)
	}()
	go func() {
		defer wg.Done()
		err4 = fetchData(baseURL+"relation", &relation)
	}()
	wg.Wait()

	if err := errors.Join(err1, err2, err3, err4); err != nil {
		return nil, err
	}

	datesById := make(map[int]DatesItem, len(dates.Index))
	for _, d := range dates.Index {
		datesById[d.Id] = d
	}

	locationsById := make(map[int]LocationsItem, len(locations.Index))
	for _, l := range locations.Index {
		locationsById[l.Id] = l
	}

	relationsById := make(map[int]RelationItem, len(relation.Index))
	for _, r := range relation.Index {
		formatted := make(map[string][]string, len(r.DatesLocations))
		for loc, concertDates := range r.DatesLocations {
			formatted[formatLocation(loc)] = concertDates
		}
		r.DatesLocations = formatted
		relationsById[r.Id] = r
	}

	artistsById := make(map[int]Data, len(artists))
	for _, artist := range artists {
		artistsById[artist.Id] = Data{
			ArtistInfo:    artist,
			DatesInfo:     datesById[artist.Id],
			LocationsInfo: locationsById[artist.Id],
			RelationInfo:  relationsById[artist.Id],
		}
	}

	application := &Application{
		Artists:     artists,
		ArtistsMap:  artistsById,
		Suggestions: buildSuggestions(artists, artistsById),
		Tmpl:        tmpl,
	}
	application.Router = newRouter(application)

	return application, nil
}

func fetchData(url string, target any) error {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("network error fetching %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API rejected request for %s with status: %d", url, resp.StatusCode)
	}

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("json decode failed for %s: %w", url, err)
	}
	return nil
}
