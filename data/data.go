package data

import (
	"encoding/json"
	"groupie-tracker/helpers"
	"groupie-tracker/models"
	"io"
	"net/http"
	"strings"
)

var (
	Artists   models.Artists
	Locations models.Locations
	Dates     models.Dates
	Relations models.Relations
)

func GetArtists() error {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return err
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(content, &Artists)
	if err != nil {
		return err
	}
	return nil
}

func GetArtistFromId(id int) models.Artist {
	artists := Artists
	if artists == nil {
		_ = GetArtists()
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

func GetLocations() error {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/locations")
	if err != nil {
		return err
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(content, &Locations)
	if err != nil {
		return err
	}
	return nil
}

func GetLocationsFromId(id int) []string {
	if Locations.Index == nil {
		_ = GetLocations()
	}
	for _, location := range Locations.Index {
		if location.Id == id {
			return helpers.CleanLocations(location.Locations)
		}
	}
	return nil
}

func GetDates() error {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/dates")
	if err != nil {
		return err
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(content, &Dates)
	if err != nil {
		return err
	}
	return nil
}

func GetDatesFromId(id int) []string {
	if Dates.Index == nil {
		_ = GetDates()
	}
	for _, date := range Dates.Index {
		if date.Id == id {
			return helpers.CleanDates(date.Dates)
		}
	}
	return nil
}

func GetRelations() error {
	res, err := http.Get("https://groupietrackers.herokuapp.com/api/relation")
	if err != nil {
		return err
	}
	defer res.Body.Close()

	content, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(content, &Relations)
	if err != nil {
		return err
	}
	return nil
}

func GetRelationFromId(id int) map[string][]string {
	if Relations.Index == nil {
		_ = GetRelations()
	}
	for _, relation := range Relations.Index {
		if relation.Id == id {
			return relation.DatesLocations
		}
	}
	return nil
}

func GetEvents(relations models.Relations) map[string][]models.Events {
	events := make(map[string][]models.Events)
	for _, relation := range relations.Index {
		name := GetArtistFromId(relation.Id).Name
		events[name] = append(events[name], GetEventsFromId(relation.Id))
	}
	return events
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
