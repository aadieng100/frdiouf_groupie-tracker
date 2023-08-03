package helpers

import (
	"groupie-tracker/data"
	"groupie-tracker/models"
	"html/template"
	"net/http"
	"regexp"
	"strings"
)

func GetArtistFromId(id int) models.Artist {
	artists := data.Artists
	if artists == nil {
		_ = data.GetArtists()
		// Handle error here
	}

	var data models.Artist
	for _, artist := range artists {
		if artist.Id == id {
			data = artist
			break
		}
	}
	return data
}

func GetLocationsFromId(id int) []string {
	if data.Locations.Index == nil {
		_ = data.GetLocations()
	}
	for _, location := range data.Locations.Index {
		if location.Id == id {
			return CleanLocations(location.Locations)
		}
	}
	return nil
}

func GetRelationFromId(id int) map[string][]string {
	if data.Relations.Index == nil {
		_ = data.GetRelations()
	}
	for _, relation := range data.Relations.Index {
		if relation.Id == id {
			return relation.DatesLocations
		}
	}
	return nil
}

func GetDatesFromId(id int) []string {
	if data.Dates.Index == nil {
		_ = data.GetDates()
	}
	for _, date := range data.Dates.Index {
		if date.Id == id {
			return CleanDates(date.Dates)
		}
	}
	return nil
}

func CleanDates(dates []string) []string {
	for i, date := range dates {
		date = strings.ReplaceAll(date, "*", "")
		dates[i] = date
	}
	return dates
}

func CleanLocations(locations []string) []string {
	for i, location := range locations {
		location = strings.ReplaceAll(location, "_", " ")
		location = strings.ReplaceAll(location, "-", " ")
		locations[i] = location
	}
	return locations
}

func GetEventsFromId(id int) models.Events {
	var events models.Events
	relations := GetRelationFromId(id)
	for location, dates := range relations {
		tmp := strings.Split(location, "-")
		country := tmp[1]
		city := tmp[0]
		events = append(events, models.Event{
			Country: country,
			City:    city,
			Dates:   dates,
		})
	}
	return events
}

func RenderPage(w http.ResponseWriter, filename string, data any) error {
	tmp, err := template.ParseFiles("./templates/layout.html", filename)
	if err != nil {
		return err
	}
	err = tmp.ExecuteTemplate(w, "layout", data)
	if err != nil {
		return err
	}
	return nil
}

func IsValidRoute(path string) bool {
	homePattern := `^/$`
	artistsPattern := `^/artists$`
	artistsNumberPattern := `^/artists/([1-9]|[1-4][0-9]|5[0-2])$`
	eventsPattern := `^/events$`

	homeRegex := regexp.MustCompile(homePattern)
	artistsRegex := regexp.MustCompile(artistsPattern)
	artistsNumberRegex := regexp.MustCompile(artistsNumberPattern)
	eventsRegex := regexp.MustCompile(eventsPattern)

	if homeRegex.MatchString(path) || artistsRegex.MatchString(path) || artistsNumberRegex.MatchString(path) || eventsRegex.MatchString(path) {
		return true
	}
	return false
}

func GetArtistDto(data models.Artist) models.ArtistDto {
	return models.ArtistDto{
		Id:           data.Id,
		Image:        data.Image,
		Name:         data.Name,
		Members:      data.Members,
		CreationDate: data.CreationDate,
		FirstAlbum:   data.FirstAlbum,
		Locations:    GetLocationsFromId(data.Id),
		ConcertDates: GetDatesFromId(data.Id),
		Relations:    GetRelationFromId(data.Id),
		//Events:       GetEventsFromId(data.Id),
	}
}

func GetEvents(relations models.Relations) map[string][]models.Events {
	events := make(map[string][]models.Events)
	for _, relation := range relations.Index {
		name := GetArtistFromId(relation.Id).Name
		events[name] = append(events[name], GetEventsFromId(relation.Id))
	}
	return events
}
