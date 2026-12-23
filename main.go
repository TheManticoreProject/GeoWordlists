package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/TheManticoreProject/GeoWordlists/modes/mode_generate"
	"github.com/TheManticoreProject/Manticore/logger"
	"github.com/TheManticoreProject/goopts/parser"
)

var (
	// Configuration
	debug bool

	// Search origin
	postalCode  string
	coordinates string

	// Search parameters
	searchRadiusKilometers int
	searchRadiusMiles      int
	searchRadiusMeters     int

	// Output options
	outputFile   string
	maxPasswords int
)

func parseArgs() error {
	ap := parser.ArgumentsParser{
		Banner: "GeoWordlists - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.0",
	}
	ap.SetOptShowBannerOnHelp(true)
	ap.SetOptShowBannerOnRun(true)

	config, err := ap.NewArgumentGroup("Configuration")
	if err != nil {
		return err
	}
	origin, err := ap.NewRequiredMutuallyExclusiveArgumentGroup("Search origin")
	if err != nil {
		return err
	}
	search, err := ap.NewRequiredMutuallyExclusiveArgumentGroup("Search parameters")
	if err != nil {
		return err
	}
	output, err := ap.NewArgumentGroup("Output options")
	if err != nil {
		return err
	}

	const defaultOutputFile = "wordlist.txt"
	var legacyNoVariant bool

	if err := errors.Join(
		config.NewBoolArgument(&debug, "", "--debug", false, "Show details about the search."),
		origin.NewStringArgument(&postalCode, "-p", "--postal-code", "", false, "French postal code."),
		origin.NewStringArgument(&coordinates, "-c", "--coordinates", "", false, "Origin coordinates (latitude,longitude)."),
		search.NewIntArgument(&searchRadiusKilometers, "-k", "--kilometers", 0, false, "Positive search radius in kilometers."),
		search.NewIntArgument(&searchRadiusMiles, "-M", "--miles", 0, false, "Positive search radius in miles."),
		search.NewIntArgument(&searchRadiusMeters, "-m", "--meters", 0, false, "Positive search radius in meters."),
		output.NewStringArgument(&outputFile, "-o", "--outputfile", defaultOutputFile, false, "Path to the plain-text wordlist."),
		output.NewStringArgument(&outputFile, "", "--output-file", defaultOutputFile, false, "Alias for --outputfile."),
		output.NewIntArgument(&maxPasswords, "", "--max-passwords", 0, false, "Maximum number of entries. Use 0 for no limit."),
		output.NewBoolArgument(&legacyNoVariant, "", "--no-variant", false, "Legacy flag. Output always contains city names only."),
	); err != nil {
		return err
	}

	ap.Parse()
	return nil
}

func run() error {
	if err := parseArgs(); err != nil {
		return fmt.Errorf("configure CLI: %w", err)
	}

	return mode_generate.Run(postalCode, coordinates, searchRadiusKilometers, searchRadiusMiles, searchRadiusMeters, outputFile, maxPasswords, debug)
}

func main() {
	if err := run(); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}
