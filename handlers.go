package main

import (
	"log"
	"net/http"
	"strconv"
)

// var tmpl *template.Template
// var baseUrl := "http://groupietracker.01edu.ai/api"
// The HTML doesn't change while the server runs, so I read it once at startup instead of on every visit.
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
	// // gives back:
	// filters = {MinCreation: 1993, MaxCreation: 0, MinAlbum: 0, MaxAlbum: 0, Members: [], Locations: ""}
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

	// 3. get all locations we will use it next
	var locationIndex LocationIndex
	err = fetchJSON(app.baseURL+"/locations", &locationIndex)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "could not load locations")
		return
	}

	// 4. artist ID → that artist's locations
	//the artist's ID AS key	// the artist's locations AKA value
	/*
		locationsByID[1] = ["north_carolina-usa" "georgia-usa" …] Queen, 8 locations

		locationsByID[2] = ["playa_del_carmen-mexico" "papeete-french_polynesia" …] SOJA, 3 locations

		locationsByID[3] = ["london-uk" "lausanne-switzerland" …] Pink Floyd, 3 locations

	*/
	locationsByID := make(map[int][]string)
	for _, item := range locationIndex.Index {
		locationsByID[item.Id] = item.Locations
		// 	round 1: item = {Id: 1, Locations: ["north_carolina-usa" "georgia-usa" ...]}
		// 	item.Locations = ["north_carolina-usa" "georgia-usa" ...]
	}

	// 5. keep only the artists that pass every gate
	// Why! It is because the Artist struct has no concert locations, so the location check needs this extra list.
	// example in case someone tried to ask more fammmmmmm
	/*
			artist = Artist{
			Id:           1,
			Image:        "https://groupietrackers.01edu.ai/api/images/queen.jpeg",
			Name:         "Queen",
			Members:      ["Freddie Mercury" "Brian May" "John Daecon" "Roger Meddows-Taylor" "Mike Grose" "Barry Mitchell" "Doug Fogie"],
			CreationDate: 1970,
			FirstAlbum:   "14-12-1973",
		}

		// 2. locationsByID[artist.Id]: artist.Id is 1, so Go looks up locationsByID[1]

		locationsByID[1] = ["north_carolina-usa" "georgia-usa" "los_angeles-usa" "saitama-japan"
		                    "osaka-japan" "nagoya-japan" "penrose-new_zealand" "dunedin-new_zealand"]

		// 3. filters: what the user chose, the same in every round
		filters = {MinCreation: 0, MaxCreation: 0, MinAlbum: 0, MaxAlbum: 0, Members: [], Locations: "texas-usa"}


	*/
	var kept []Artist
	for _, artist := range artists {
		if matches(artist, locationsByID[artist.Id], filters) {
			kept = append(kept, artist)
		}
	}
	/*
			// round 1
			// artist                   = Queen, CreationDate 1970
			// locationsByID[artist.Id] = locationsByID[1] = ["north_carolina-usa" "georgia-usa" ...]
			// matches: 1970 < 1995 → false
			// kept = []

		// round 2
		// artist                   = SOJA, CreationDate 1997
		// locationsByID[artist.Id] = locationsByID[2] = ["playa_del_carmen-mexico" "papeete-french_polynesia" ...]
		// matches: 1997 < 1995? no, nothing else chosen → true
		// kept = [SOJA]


	*/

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
