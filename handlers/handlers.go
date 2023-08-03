package handlers

import (
	"groupie-tracker/data"
	"groupie-tracker/helpers"
	"groupie-tracker/models"
	"net/http"
	"strconv"
	"strings"
)

type error struct {
	ErrorNumber      int
	ErrorData        string
	ErrorDescription string
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		ErrorHandler(http.StatusMethodNotAllowed, w, r)
		return
	}
	if !helpers.IsValidRoute(r.URL.Path) {
		ErrorHandler(http.StatusNotFound, w, r)
		return
	}

	err := data.GetArtists()
	if err != nil {
		ErrorHandler(http.StatusInternalServerError, w, r)
		return
	}

	var artists []models.ArtistDto
	for i := 1; i <= 4; i++ {
		artist := helpers.GetArtistFromId(i)
		artists = append(artists, helpers.GetArtistDto(artist))
	}
	err = helpers.RenderPage(w, "./templates/index.html", artists)
	if err != nil {
		ErrorHandler(http.StatusNotFound, w, r)
		return
	}
}

func AllArtistHandler(w http.ResponseWriter, r *http.Request) {
	err := data.GetArtists()
	if err != nil {
		ErrorHandler(http.StatusInternalServerError, w, r)
		return
	}

	err = helpers.RenderPage(w, "./templates/artists.html", data.Artists)
	if err != nil {
		ErrorHandler(http.StatusNotFound, w, r)
		return
	}
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	err := data.GetArtists()
	if err != nil {
		ErrorHandler(http.StatusInternalServerError, w, r)
		return
	}
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/artists/"))
	if err != nil || id > len(data.Artists) {
		ErrorHandler(http.StatusNotFound, w, r)
		return
	}

	data := helpers.GetArtistFromId(id)
	err = helpers.RenderPage(w, "./templates/artist.html", helpers.GetArtistDto(data))
	if err != nil {
		ErrorHandler(http.StatusNotFound, w, r)
		return
	}
}

func ErrorHandler(num int, w http.ResponseWriter, r *http.Request) {
	var text, description string

	switch num {
	case 405:
		text = "Bad Method"
		description = "The requested method is not allowed for this resource."
	case 400:
		text = "Bad Request."
		description = "Please check the informations you entered"
	case 404:
		text = "Not Found."
		description = "The page you are looking for cannot be found."
	case 500:
		text = "Internal Server Error."
		description = "Something unexpected happened on the server."
	}

	w.WriteHeader(num)
	
	err := helpers.RenderPage(w, "./templates/error.html", error{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
	if err != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
}

// func LocationsHandler(w http.ResponseWriter, r *http.Request) {
// // 	//locations := data.Locations
// // 	if data.Locations.Index == nil {
// // 		_ = data.GetLocations()
// // 	}
// // 	fmt.Fprintln(w, data.Locations)
// // 	fmt.Fprintln(w, helpers.GetLocationsFromId(1))
// // }

// // func DatesHandler(w http.ResponseWriter, r *http.Request) {
// // 	if data.Dates.Index == nil {
// // 		_ = data.GetDates()
// // 	}

// // 	fmt.Fprintln(w, data.Dates)
// // }

// func EventsHandler(w http.ResponseWriter, r *http.Request) {
// 	if data.Relations.Index == nil {
// 		_ = data.GetRelations()
// 	}
// 	events := helpers.GetEvents(data.Relations)
// 	err := helpers.RenderPage(w, "./templates/events.html", events)
// 	if err != nil {
// 		fmt.Println(err)
// 		w.Write([]byte("Not found"))
// 		return
// 	}
// }
