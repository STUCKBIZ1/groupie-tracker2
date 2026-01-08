package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"

	model "gr-tr/src/models"
)

const ARTIST_URL = "https://groupietrackers.herokuapp.com/api/artists"

func getArtists() ([]model.Artist, error) {
	resp, err := http.Get(ARTIST_URL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, http.ErrHandlerTimeout
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var artists []model.Artist
	if err := json.Unmarshal(body, &artists); err != nil {
		return nil, err
	}
	fmt.Println(artists)

	return artists, nil
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// ❌ Wrong path
	if r.URL.Path != "/" {
		ErrorHandler(
			w,
			r,
			http.StatusNotFound,
			"404 - Page Not Found",
			"The page you are looking for does not exist.",
		)
		return
	}

	// Get artists
	artists, err := getArtists()
	if err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Server Error",
			"Failed to load artists data.",
		)
		return
	}

	// Parse template
	tmpl, err := template.ParseFiles("template/index.html")
	if err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Template Error",
			"Unable to load page template.",
		)
		return
	}

	// Execute template
	err = tmpl.Execute(w, artists)
	if err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Render Error",
			"Failed to render page.",
		)
		return
	}
}
