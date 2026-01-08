package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	hook "gr-tr/src/hook"
	model "gr-tr/src/models"
)

type T_ArtistData struct {
	Artist   model.Artist
	Relation model.Relation
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	// 1️⃣ Validate query param
	artistID := r.URL.Query().Get("id")
	if artistID == "" {
		ErrorHandler(
			w,
			r,
			http.StatusBadRequest,
			"400 - Bad Request",
			"Artist ID is missing.",
		)
		return
	}

	// 2️⃣ Build API URL
	artistURL := fmt.Sprintf("%s/%s", ARTIST_URL, artistID)

	// 3️⃣ Call API
	data, err := hook.ApiCall(artistURL)
	if err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - API Error",
			"Failed to fetch artist data.",
		)
		return
	}

	// 4️⃣ Decode JSON
	var artist model.Artist
	var d_relation model.Relation

	if err := json.Unmarshal(data, &artist); err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Data Error",
			"Failed to parse artist data.",
		)
		return
	}
	relation, err := hook.ApiCall(artist.Relations)
	if err != nil {
		// err
	}
	if err := json.Unmarshal(relation, &d_relation); err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Data Error",
			"Failed to parse artist data.",
		)
		return
	}

	// 5️⃣ Prepare template data
	dArtistData := T_ArtistData{
		Artist:   artist,
		Relation: d_relation,
	}

	// 6️⃣ Render template
	tmpl, err := template.ParseFiles("template/artist.html")
	if err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Template Error",
			"Unable to load artist page.",
		)
		return
	}

	if err := tmpl.Execute(w, dArtistData); err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Render Erelations  ror",
			"Unable to render artist page.",
		)
		return
	}
}
