package mode_generate

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/TheManticoreProject/GeoWordlists/core"
	"github.com/TheManticoreProject/GeoWordlists/core/dataset"
	"github.com/TheManticoreProject/GeoWordlists/core/models"
	"github.com/TheManticoreProject/GeoWordlists/core/utils"
	"github.com/TheManticoreProject/Manticore/logger"
)

// Run writes the unique city names within the requested radius in order of distance.
//
// Parameters:
//
//	postalCode (string): French postal code for the search origin.
//	coordinates (string): Latitude and longitude as an alternative to a postal code.
//	radiusKilometers, radiusMiles, radiusMeters (int): Search radius. One value must be positive.
//	outputFile (string): Path to the generated wordlist.
//	maxPasswords (int): Maximum number of entries. Zero means no limit.
//	debug (bool): Whether to show additional search details.
//
// Returns:
//
//	An error if the search or file write fails, nil otherwise.
func Run(postalCode, coordinates string, radiusKilometers, radiusMiles, radiusMeters int, outputFile string, maxPasswords int, debug bool) error {
	cities := dataset.NewDataset()
	latitude, longitude, err := resolveOrigin(cities, postalCode, coordinates)
	if err != nil {
		return err
	}

	var entries []models.CityEntry
	switch {
	case radiusKilometers > 0:
		logger.Info(fmt.Sprintf("Search radius is %d km", radiusKilometers))
		entries = cities.GetCityEntriesAroundKilometers(latitude, longitude, float64(radiusKilometers))
	case radiusMiles > 0:
		logger.Info(fmt.Sprintf("Search radius is %d mi", radiusMiles))
		entries = cities.GetCityEntriesAroundMiles(latitude, longitude, float64(radiusMiles))
	case radiusMeters > 0:
		logger.Info(fmt.Sprintf("Search radius is %d m", radiusMeters))
		entries = cities.GetCityEntriesAroundMeters(latitude, longitude, float64(radiusMeters))
	default:
		return fmt.Errorf("search radius must be positive")
	}

	if debug {
		logger.Debug(fmt.Sprintf("Found %d city records before deduplication", len(entries)))
	}

	candidates := make([]string, 0, len(entries))
	for _, entry := range entries {
		candidates = append(candidates, entry.PlaceName)
	}
	wordlist := core.NewWordlist(outputFile)
	wordlist.AddUniqueWords(candidates)

	if maxPasswords > 0 && len(wordlist.Wordlist) > maxPasswords {
		logger.Info(fmt.Sprintf("Limiting output to %d city names", maxPasswords))
		wordlist.Wordlist = wordlist.Wordlist[:maxPasswords]
	}

	if err := os.MkdirAll(filepath.Dir(outputFile), 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := wordlist.Write(); err != nil {
		return err
	}

	logger.Print(fmt.Sprintf("Wrote %d city names to %q", len(wordlist.Wordlist), outputFile))
	return nil
}

func resolveOrigin(cities *dataset.Dataset, postalCode, coordinates string) (float64, float64, error) {
	if coordinates != "" {
		latitude, longitude, err := utils.ParseCoordinates(coordinates)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid search origin: %w", err)
		}
		logger.Info(fmt.Sprintf("Using coordinates %f, %f as origin", latitude, longitude))
		return latitude, longitude, nil
	}

	if postalCode == "" {
		return 0, 0, fmt.Errorf("search origin must be a postal code or coordinates")
	}
	matches := cities.GetCityEntriesByPostalCodeInCountry("FR", postalCode)
	if len(matches) == 0 {
		return 0, 0, fmt.Errorf("no city found with postal code %q", postalCode)
	}
	city := matches[0]
	logger.Info(fmt.Sprintf("Using %s (%f, %f) as origin", city.PlaceName, city.Latitude, city.Longitude))
	return city.Latitude, city.Longitude, nil
}
