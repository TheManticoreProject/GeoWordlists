package models

type CityEntry struct {
	CountryCode string  `json:"country_code"`
	PostalCode  string  `json:"postal_code"`
	PlaceName   string  `json:"place_name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}
