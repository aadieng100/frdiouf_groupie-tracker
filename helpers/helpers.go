package helpers

import (
	"html/template"
	"net/http"
	"regexp"
	"strings"
)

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

	homeRegex := regexp.MustCompile(homePattern)
	artistsRegex := regexp.MustCompile(artistsPattern)
	artistsNumberRegex := regexp.MustCompile(artistsNumberPattern)

	if homeRegex.MatchString(path) || artistsRegex.MatchString(path) || artistsNumberRegex.MatchString(path) {
		return true
	}
	return false
}
