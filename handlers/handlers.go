package handlers

import (
	"fmt"
	"groupie-tracker/data"
	"groupie-tracker/helpers"
	"groupie-tracker/models"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// if r.URL.Path != "/" {
	// 	w.Write([]byte("Forbidden"))
	// 	return
	// }

	err := helpers.RenderPage(w, "./templates/index.html", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func AllArtistHandler(w http.ResponseWriter, r *http.Request) {
	err := data.GetArtists()
	if err != nil {
		//handle error properly here
		log.Fatal(err)
	}

	err = helpers.RenderPage(w, "./templates/artists.html", data.Artists)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	artists := data.Artists
	if artists == nil {
		_ = data.GetArtists()
		// Handle error here
	}

	id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/artists/"))
	//TODO: HANDLE THE ERROR
	var data models.Artist
	for _, artist := range artists {
		if artist.Id == id {
			data = artist
			break
		}
	}

	err := helpers.RenderPage(w, "./templates/artist.html", helpers.GetArtistDto(data))
	if err != nil {
		return
	}
}

// func LocationsHandler(w http.ResponseWriter, r *http.Request) {
// 	//locations := data.Locations
// 	if data.Locations.Index == nil {
// 		_ = data.GetLocations()
// 	}
// 	fmt.Fprintln(w, data.Locations)
// 	fmt.Fprintln(w, helpers.GetLocationsFromId(1))
// }

// func DatesHandler(w http.ResponseWriter, r *http.Request) {
// 	if data.Dates.Index == nil {
// 		_ = data.GetDates()
// 	}

// 	fmt.Fprintln(w, data.Dates)
// }

// func RelationsHandler(w http.ResponseWriter, r *http.Request) {
// 	if data.Relations.Index == nil {
// 		_ = data.GetRelations()
// 	}

// 	fmt.Fprintln(w, data.Relations)
// }

func EventsHandler(w http.ResponseWriter, r *http.Request) {
	if data.Relations.Index == nil {
		_ = data.GetRelations()
	}
	events := helpers.GetEvents(data.Relations)
	for _, event := range events {
		fmt.Fprintln(w, event)
		fmt.Fprintln(w, "================================================================================")
	}
}
