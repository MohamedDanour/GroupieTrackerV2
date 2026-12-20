package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
)

func main() {
	// the main is being called once at startup
	mux := http.NewServeMux()
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal(err)
	}
	app := &App{
		tmpl:    tmpl,
		baseURL: "https://groupietrackers.01edu.ai/api",
	}	

	// CSS and other files from the static/ folder
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// pages
	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/artist", app.artist)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Server running on http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))

}
