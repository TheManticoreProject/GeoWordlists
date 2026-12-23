package dataset

import (
	"sort"

	"github.com/TheManticoreProject/GeoWordlists/core/dataset/france"
	"github.com/TheManticoreProject/GeoWordlists/core/models"
	"github.com/TheManticoreProject/GeoWordlists/core/utils"
)

type Dataset struct {
	CountryCodesToCountryDataset map[string][]models.CityEntry
}

func NewDataset() *Dataset {
	d := &Dataset{
		CountryCodesToCountryDataset: make(map[string][]models.CityEntry),
	}

	// Populate the dataset
	d.CountryCodesToCountryDataset["FR"] = france.DatasetFrance

	return d
}

// GetCityEntries returns all city entries from all country datasets combined into a single slice.
// This is useful when you need to search or process all cities regardless of their country.
func (d *Dataset) GetCityEntries() []models.CityEntry {
	allEntries := []models.CityEntry{}
	for _, countryDataset := range d.CountryCodesToCountryDataset {
		allEntries = append(allEntries, countryDataset...)
	}
	return allEntries
}

// GetCityEntriesByPostalCodeInCountry returns all city entries that match the given postal code in the given country.
// This is useful when you need to search for cities by their postal code in a specific country.
func (d *Dataset) GetCityEntriesByPostalCodeInCountry(countryCode string, postalCode string) []models.CityEntry {
	allEntries := []models.CityEntry{}
	for _, entry := range d.CountryCodesToCountryDataset[countryCode] {
		if entry.PostalCode == postalCode {
			allEntries = append(allEntries, entry)
		}
	}
	return allEntries
}

// GetCityEntriesByPlaceName returns all city entries that match the given place name in the given country.
// This is useful when you need to search for cities by their place name in the world.
func (d *Dataset) GetCityEntriesByPlaceName(placeName string) []models.CityEntry {
	allEntries := []models.CityEntry{}
	for _, countryDataset := range d.CountryCodesToCountryDataset {
		for _, entry := range countryDataset {
			if entry.PlaceName == placeName {
				allEntries = append(allEntries, entry)
			}
		}
	}
	return allEntries
}

// GetCityEntriesByLatitude returns all city entries that match the given latitude in the world.
// This is useful when you need to search for cities by their latitude in the world.
func (d *Dataset) GetCityEntriesByLatitude(latitude float64) []models.CityEntry {
	allEntries := []models.CityEntry{}
	for _, countryDataset := range d.CountryCodesToCountryDataset {
		for _, entry := range countryDataset {
			if entry.Latitude == latitude {
				allEntries = append(allEntries, entry)
			}
		}
	}
	return allEntries
}

// GetCityEntriesByLongitude returns all city entries that match the given longitude in the world.
// This is useful when you need to search for cities by their longitude in the world.
func (d *Dataset) GetCityEntriesByLongitude(longitude float64) []models.CityEntry {
	allEntries := []models.CityEntry{}
	for _, countryDataset := range d.CountryCodesToCountryDataset {
		for _, entry := range countryDataset {
			if entry.Longitude == longitude {
				allEntries = append(allEntries, entry)
			}
		}
	}
	return allEntries
}

// GetCityEntriesByLatitudeAndLongitude returns all city entries that match the given latitude and longitude in the world.
// This is useful when you need to search for cities by their latitude and longitude in the world.
func (d *Dataset) GetCityEntriesByLatitudeAndLongitude(latitude float64, longitude float64) []models.CityEntry {
	allEntries := []models.CityEntry{}
	for _, countryDataset := range d.CountryCodesToCountryDataset {
		for _, entry := range countryDataset {
			if entry.Latitude == latitude && entry.Longitude == longitude {
				allEntries = append(allEntries, entry)
			}
		}
	}
	return allEntries
}

// GetCityEntriesAroundKilometers returns all city entries that match the given latitude and longitude in the world.
// This is useful when you need to search for cities by their latitude and longitude in the world.
func (d *Dataset) GetCityEntriesAroundKilometers(latitude float64, longitude float64, radiusKilometers float64) []models.CityEntry {
	return d.GetCityEntriesAroundMeters(latitude, longitude, radiusKilometers*1000)
}

// GetCityEntriesAroundMiles returns all city entries that match the given latitude and longitude in the world.
// This is useful when you need to search for cities by their latitude and longitude in the world.
func (d *Dataset) GetCityEntriesAroundMiles(latitude float64, longitude float64, radiusMiles float64) []models.CityEntry {
	return d.GetCityEntriesAroundMeters(latitude, longitude, radiusMiles*1609.344)
}

// GetCityEntriesAroundMeters returns all city entries that match the given latitude and longitude in the world.
// This is useful when you need to search for cities by their latitude and longitude in the world.
func (d *Dataset) GetCityEntriesAroundMeters(latitude float64, longitude float64, radiusMeters float64) []models.CityEntry {
	allEntries := []models.DistanceToCityEntry{}
	for _, countryDataset := range d.CountryCodesToCountryDataset {
		for _, entry := range countryDataset {
			if utils.HaversineDistance([2]float64{latitude, longitude}, [2]float64{entry.Latitude, entry.Longitude}) <= radiusMeters {
				allEntries = append(allEntries, models.DistanceToCityEntry{
					Distance: utils.HaversineDistance([2]float64{latitude, longitude}, [2]float64{entry.Latitude, entry.Longitude}),
					City:     entry,
				})
			}
		}
	}

	// Sort by distance
	sort.Slice(allEntries, func(i, j int) bool {
		return allEntries[i].Distance < allEntries[j].Distance
	})

	closestEntries := []models.CityEntry{}
	for _, entry := range allEntries {
		closestEntries = append(closestEntries, entry.City)
	}

	return closestEntries
}
