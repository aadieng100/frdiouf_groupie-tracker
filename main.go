package main

import (
	"fmt"
	"groupie-tracker/handlers"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/artists", handlers.AllArtistHandler)
	mux.HandleFunc("/artists/", handlers.ArtistHandler)
	// mux.HandleFunc("/locations", handlers.LocationsHandler)
	// mux.HandleFunc("/dates", handlers.DatesHandler)
	mux.HandleFunc("/events", handlers.EventsHandler)

	fileserver := http.FileServer(http.Dir("./static"))

	mux.Handle("/static/", http.StripPrefix("/static", fileserver))

	fmt.Println("Listenning at http://localhost:8080....")

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		return
	}
}
