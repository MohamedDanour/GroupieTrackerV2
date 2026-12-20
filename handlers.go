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

	// 1. what does the user want?
	urlValues := r.URL.Query() 
	// http://localhost:8080/?minCreation=1958&maxCreation=1961&minAlbum=&maxAlbum=&locations=
	filters, err := parseFilters(urlValues)

	if err != nil {
		renderError(w, http.StatusBadRequest, "bad filter values")
		return
	}

	// 2. get all artists
	var artists []Artist
	err = fetchJSON(app.baseURL+"/artists", &artists)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load artists")
		return
	}

	// 3. get all locations (gate 4 needs them)
	var locationIndex LocationIndex
	err = fetchJSON(app.baseURL+"/locations", &locationIndex)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load locations")
		return
	}

	// 4. artist ID → that artist's locations
	locationsByID := make(map[int][]string)
	for _, item := range locationIndex.Index {
		locationsByID[item.Id] = item.Locations
	}
	/*
		locationsByID[1] = ["north_carolina-usa" "georgia-usa" …] Queen, 8 locations

		locationsByID[2] = ["playa_del_carmen-mexico" "papeete-french_polynesia" …] SOJA, 3 locations

		locationsByID[3] = ["london-uk" "lausanne-switzerland" …] Pink Floyd, 3 locations

	*/

	// 5. keep only the artists that pass every gate
	// Why! It is because the Artist struct has no concert locations, so the location check needs this extra list.
	var kept []Artist
	for _, artist := range artists {
		if matches(artist, locationsByID[artist.Id], filters) {
			kept = append(kept, artist)
		}
	}
	page := HomePage{
		Artists:       kept,
		CreationYears: years(1958, 2015),
		AlbumYears:    years(1963, 2018),
		Locations:     uniqueLocations(locationIndex.Index),
	}
	// 6. show only the kept artists
	err = app.tmpl.ExecuteTemplate(w, "index.html", page)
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
	var locationIndex LocationIndex
	err = fetchJSON(app.baseURL+"/locations", &locationIndex)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load locations")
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
