package models

type DistanceToCityEntry struct {
	Distance float64   `json:"distance"`
	City     CityEntry `json:"city"`
}
