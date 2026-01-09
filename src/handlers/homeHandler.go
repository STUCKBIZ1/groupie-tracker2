package handler

import (
	"html/template"
	"net/http"

	hook "gr-tr/src/hook"
	model "gr-tr/src/models"
)

const ARTIST_URL = "https://groupietrackers.herokuapp.com/api/artists"

func HomeHandler(w http.ResponseWriter, r *http.Request) {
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

	var artists []model.Artist

	_, err := hook.ApiCall(ARTIST_URL, &artists)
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
