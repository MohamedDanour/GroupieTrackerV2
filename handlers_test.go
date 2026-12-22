package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// reply returns a handler that always answers with the given JSON.
func reply(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}
}

// fakeAPI is a small stand-in for the real groupie tracker API.
func fakeAPI() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/artists", reply(`[{"id":1,"name":"Queen","image":"queen.jpg","members":["Freddie Mercury"],"creationDate":1970,"firstAlbum":"14-12-1973"}]`))
	mux.HandleFunc("/api/artists/1", reply(`{"id":1,"name":"Queen","image":"queen.jpg","members":["Freddie Mercury","Brian May"],"creationDate":1970,"firstAlbum":"14-12-1973"}`))
	mux.HandleFunc("/api/artists/999", reply(`{"id":0,"name":""}`))
	mux.HandleFunc("/api/relation/1", reply(`{"id":1,"datesLocations":{"london-uk":["10-02-2020"]}}`))
	mux.HandleFunc("/api/locations", reply(`{"index":[{"id":1,"locations":["london-uk"]}]}`))
	mux.HandleFunc("/api/locations/1", reply(`{"id":1,"locations":["london-uk"]}`))
	mux.HandleFunc("/api/dates/1", reply(`{"id":1,"dates":["10-02-2020"]}`))
	return httptest.NewServer(mux)
}

// newTestApp builds an App with the real templates and the given API URL.
func newTestApp(t *testing.T, baseURL string) *App {
	t.Helper()
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	return &App{tmpl: tmpl, baseURL: baseURL}
}

func TestHome(t *testing.T) {
	api := fakeAPI()
	defer api.Close()
	app := newTestApp(t, api.URL+"/api")

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{"home page", http.MethodGet, "/", http.StatusOK},
		{"unknown path", http.MethodGet, "/blabla", http.StatusNotFound},
		{"wrong method", http.MethodPost, "/", http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			app.home(rec, req)

			if rec.Code != tt.want {
				t.Errorf("got status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestHomeShowsArtists(t *testing.T) {
	api := fakeAPI()
	defer api.Close()
	app := newTestApp(t, api.URL+"/api")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	app.home(rec, req)

	if !strings.Contains(rec.Body.String(), "Queen") {
		t.Error("home page does not show the artist name")
	}
}

func TestArtist(t *testing.T) {
	api := fakeAPI()
	defer api.Close()
	app := newTestApp(t, api.URL+"/api")

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{"valid artist", http.MethodGet, "/artist?id=1", http.StatusOK},
		{"id not a number", http.MethodGet, "/artist?id=abc", http.StatusBadRequest},
		{"id zero", http.MethodGet, "/artist?id=0", http.StatusBadRequest},
		{"no id", http.MethodGet, "/artist", http.StatusBadRequest},
		{"artist does not exist", http.MethodGet, "/artist?id=999", http.StatusNotFound},
		{"wrong method", http.MethodPost, "/artist?id=1", http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			app.artist(rec, req)

			if rec.Code != tt.want {
				t.Errorf("got status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestArtistShowsDetails(t *testing.T) {
	api := fakeAPI()
	defer api.Close()
	app := newTestApp(t, api.URL+"/api")

	req := httptest.NewRequest(http.MethodGet, "/artist?id=1", nil)
	rec := httptest.NewRecorder()
	app.artist(rec, req)

	body := rec.Body.String()
	for _, want := range []string{"Queen", "Brian May", "london-uk", "10-02-2020"} {
		if !strings.Contains(body, want) {
			t.Errorf("artist page is missing %q", want)
		}
	}
}

func TestAPIDown(t *testing.T) {
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer down.Close()
	app := newTestApp(t, down.URL+"/api")

	rec := httptest.NewRecorder()
	app.home(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("home: got status %d, want 500", rec.Code)
	}

	rec = httptest.NewRecorder()
	app.artist(rec, httptest.NewRequest(http.MethodGet, "/artist?id=1", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("artist: got status %d, want 500", rec.Code)
	}
}
