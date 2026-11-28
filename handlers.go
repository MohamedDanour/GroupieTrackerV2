package main

import (
	"log"
	"net/http"
	"strconv"
)

func renderError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)    // for the network
	w.Write([]byte(message)) // what is being displayed in the page
}

func (app *App) home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, "page not found")
		return
	}
	var artists []Artist
	err := fetchJSON(app.baseURL+"/artists", &artists)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load artists")
		return
	}
	err = app.tmpl.ExecuteTemplate(w, "index.html", artists)
	if err != nil {
		log.Println("template error:", err)
	}
}

func (app *App) artist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := r.URL.Query().Get("id")
	num, err := strconv.Atoi(id)
	if err != nil || num < 1 {
		renderError(w, http.StatusBadRequest, "invalid artist id")
		return
	}
	var artist Artist
	err = fetchJSON(app.baseURL+"/artists/"+id, &artist)

	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load artist")
		return
	}
	if artist.Id != num {
		renderError(w, http.StatusNotFound, "Page not found")
		return
	}
	var relation Relation
	err = fetchJSON(app.baseURL+"/relation/"+id, &relation)

	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load artist")
		return
	}
	var locations Location
	err = fetchJSON(app.baseURL+"/locations/"+id, &locations)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load locations")
		return
	}

	var dates Date
	err = fetchJSON(app.baseURL+"/dates/"+id, &dates)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load dates")
		return
	}
	page := ArtistPage{
		ArtistAllData:           artist,
		ArtistDatesAndLocations: relation,
		ArtistLocations:         locations,
		ArtistDates:             dates,
	}
	err = app.tmpl.ExecuteTemplate(w, "artist.html", page)
	if err != nil {
		log.Println("template error:", err)
	}
}
