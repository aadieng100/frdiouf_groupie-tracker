package models

type Events []Event

type Event struct {
	Country string
	City    string
	Dates    []string
}
