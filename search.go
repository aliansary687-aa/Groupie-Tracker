package main

import (
	"strconv"
	"strings"
	"unicode"
)

type Suggestion struct {
	Value string
	Type  string
}

func buildSuggestions(artists []Artist, artistsMap map[int]Data) []Suggestion {
	var suggestions []Suggestion
	seen := make(map[string]bool)

	addUnique := func(value, label string) {
		key := strings.ToLower(value) + "|" + label
		if !seen[key] {
			seen[key] = true
			suggestions = append(suggestions, Suggestion{
				Value: value,
				Type:  label,
			})
		}
	}

	for _, artist := range artists {
		addUnique(artist.Name, "artist/band")
		addUnique(strconv.Itoa(artist.CreationDate), "creation date")
		addUnique(artist.FirstAlbum, "first album")

		for _, member := range artist.Members {
			addUnique(member, "member")
		}

		if fullData, ok := artistsMap[artist.Id]; ok {
			for _, loc := range fullData.LocationsInfo.Locations {
				addUnique(formatLocation(loc), "location")
			}
		}
	}

	return suggestions
}

func (s *Application) filterArtists(query string) []Artist {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return s.Artists
	}

	var results []Artist
	for _, artist := range s.Artists {
		if s.matchesArtist(artist, q) {
			results = append(results, artist)
		}
	}
	return results
}

func (s *Application) matchesArtist(artist Artist, q string) bool {
	if strings.Contains(strings.ToLower(artist.Name), q) {
		return true
	}

	if strings.Contains(strconv.Itoa(artist.CreationDate), q) {
		return true
	}

	if strings.Contains(strings.ToLower(artist.FirstAlbum), q) {
		return true
	}

	for _, member := range artist.Members {
		if strings.Contains(strings.ToLower(member), q) {
			return true
		}
	}

	if fullData, ok := s.ArtistsMap[artist.Id]; ok {
		for _, loc := range fullData.LocationsInfo.Locations {
			rawLoc := strings.ToLower(loc)
			formattedLoc := strings.ToLower(formatLocation(loc))
			plainLoc := strings.ReplaceAll(strings.ReplaceAll(rawLoc, "_", " "), "-", " ")

			if strings.Contains(rawLoc, q) || strings.Contains(formattedLoc, q) || strings.Contains(plainLoc, q) {
				return true
			}
		}
	}

	return false
}

func formatLocation(loc string) string {
	parts := strings.Split(loc, "-")
	for i, part := range parts {
		words := strings.Split(part, "_")
		for j, word := range words {
			upper := strings.ToUpper(word)
			if upper == "USA" || upper == "UK" {
				words[j] = upper
				continue
			}
			runes := []rune(strings.ToLower(word))
			if len(runes) > 0 {
				runes[0] = unicode.ToUpper(runes[0])
				words[j] = string(runes)
			}
		}
		parts[i] = strings.Join(words, " ")
	}
	return strings.Join(parts, ", ")
}
