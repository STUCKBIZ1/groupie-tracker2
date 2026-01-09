package handler

import (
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

	artistURL := fmt.Sprintf("%s/%s", ARTIST_URL, artistID)
	var artist model.Artist
	var d_relation model.Relation
	_, err := hook.ApiCall(artistURL, &artist)
	if err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Data Error",
			"Failed to parse artist data.",
		)
		return
	}
	_, err = hook.ApiCall(artist.Relations, &d_relation)
	if err != nil {
		ErrorHandler(
			w,
			r,
			http.StatusInternalServerError,
			"500 - Data Error",
			"Failed to parse artist data. ",
		)
		return
	}
	dArtistData := T_ArtistData{
		Artist:   artist,
		Relation: d_relation,
	}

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
