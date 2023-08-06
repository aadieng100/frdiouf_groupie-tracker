package data

import (
	"encoding/json"
	"groupie-tracker/models"
	"io"
	"net/http"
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
