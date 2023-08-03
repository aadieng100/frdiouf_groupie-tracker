package models

type Dates struct {
	Index []struct  {
		Id    int    `json:"id"`
		Dates []string `json:"dates"`
	}
}