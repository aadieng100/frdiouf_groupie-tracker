package main

import (
	"fmt"
	"groupie-tracker/handlers"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/artists", handlers.AllArtistHandler)
	mux.HandleFunc("/artists/", handlers.ArtistHandler)
	fileserver := http.FileServer(http.Dir("./static"))

	mux.Handle("/static/", http.StripPrefix("/static", fileserver))

	fmt.Println("Listenning at http://localhost:8080....")

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}
}
