package helpers

import (
	"groupie-tracker/data"
	"groupie-tracker/models"
	"html/template"
	"net/http"
	"strings"
)

func GetLocationsFromId(id int) []string {
	if data.Locations.Index == nil {
		_ = data.GetLocations()
	}
	for _, location := range data.Locations.Index {
		if location.Id == id {
			return location.Locations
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
			return date.Dates
		}
	}
	return nil
}

func GetEventsFromId(id int) models.Events {
	var events models.Events
	relations := GetRelationFromId(id)
	for location, dates := range relations {
		tmp := strings.Split(location, "-")
		//country := strings.ToTitle(tmp[1])
		country := tmp[1]
		//city := strings.ToTitle(tmp[0])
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
		Events:       GetEventsFromId(data.Id),
	}
}

func GetEvents(relations models.Relations) (events []models.Events) {
	for _, relation := range relations.Index {
		events = append(events, GetEventsFromId(relation.Id))
	}
	return events
}
