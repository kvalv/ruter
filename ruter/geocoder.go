package ruter

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type GeocoderResponse struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

type Feature struct {
	Type       string      `json:"type"`
	Geometry   Geometry    `json:"geometry"`
	Properties Properties  `json:"properties"`
}

type Geometry struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}

type Properties struct {
	ID           string   `json:"id"`
	GID          string   `json:"gid"`
	Name         string   `json:"name"`
	Category     []string `json:"category"`
	Label        string   `json:"label"`
	County       string   `json:"county,omitempty"`
	Locality     string   `json:"locality,omitempty"`
	TariffZones  []string `json:"tariffZones,omitempty"`
}

var GeocoderURI = "https://api.entur.io/geocoder/v1/autocomplete"

func FindStopPlace(name string) (StopPlace, error) {
	// First, try to find in known stop places with ID/name/alias priority
	if stop, err := FindStopPlaceByName(name); err == nil {
		return *stop, nil
	}

	// Clean up the input name - remove directional qualifiers for now
	searchName := strings.ToLower(strings.TrimSpace(name))
	
	// Remove common directional words
	directionalWords := []string{"west", "east", "north", "south", "vestover", "østover", "nordover", "sørover"}
	for _, dir := range directionalWords {
		searchName = strings.ReplaceAll(searchName, " "+dir, "")
		searchName = strings.ReplaceAll(searchName, dir+" ", "")
	}
	
	searchName = strings.TrimSpace(searchName)

	params := url.Values{}
	params.Set("text", searchName)
	params.Set("size", "10")
	params.Set("lang", "no")

	req, err := http.NewRequest("GET", GeocoderURI+"?"+params.Encode(), nil)
	if err != nil {
		return StopPlace{}, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("ET-Client-Name", "kvalv-ruter-departure")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return StopPlace{}, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	var geocoderResp GeocoderResponse
	if err := json.NewDecoder(resp.Body).Decode(&geocoderResp); err != nil {
		return StopPlace{}, fmt.Errorf("failed to decode response: %w", err)
	}

	// Look for stop places in the results
	for _, feature := range geocoderResp.Features {
		// Check if this is a stop place (various categories for different transport modes)
		isStopPlace := false
		for _, category := range feature.Properties.Category {
			if strings.Contains(category, "Stop") || 
			   strings.Contains(category, "tram") || 
			   strings.Contains(category, "metro") || 
			   strings.Contains(category, "bus") || 
			   strings.Contains(category, "Station") {
				isStopPlace = true
				break
			}
		}

		if isStopPlace && strings.HasPrefix(feature.Properties.ID, "NSR:StopPlace:") {
			return StopPlace{
				ID:   feature.Properties.ID,
				Name: feature.Properties.Name,
				Lat:  feature.Geometry.Coordinates[1], // latitude is second coordinate
				Lon:  feature.Geometry.Coordinates[0], // longitude is first coordinate
			}, nil
		}
	}

	return StopPlace{}, ErrStopPlaceNotFound
}

func SearchStop(name string) ([]StopPlace, error) {
	// Clean up the input name - remove directional qualifiers for now
	searchName := strings.ToLower(strings.TrimSpace(name))
	
	// Remove common directional words
	directionalWords := []string{"west", "east", "north", "south", "vestover", "østover", "nordover", "sørover"}
	for _, dir := range directionalWords {
		searchName = strings.ReplaceAll(searchName, " "+dir, "")
		searchName = strings.ReplaceAll(searchName, dir+" ", "")
	}
	
	searchName = strings.TrimSpace(searchName)

	params := url.Values{}
	params.Set("text", searchName)
	params.Set("size", "10")
	params.Set("lang", "no")

	req, err := http.NewRequest("GET", GeocoderURI+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("ET-Client-Name", "kvalv-ruter-departure")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	var geocoderResp GeocoderResponse
	if err := json.NewDecoder(resp.Body).Decode(&geocoderResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var results []StopPlace
	
	// Look for stop places in the results
	for _, feature := range geocoderResp.Features {
		// Check if this is a stop place (various categories for different transport modes)
		isStopPlace := false
		for _, category := range feature.Properties.Category {
			if strings.Contains(category, "Stop") || 
			   strings.Contains(category, "tram") || 
			   strings.Contains(category, "metro") || 
			   strings.Contains(category, "bus") || 
			   strings.Contains(category, "Station") {
				isStopPlace = true
				break
			}
		}

		if isStopPlace && strings.HasPrefix(feature.Properties.ID, "NSR:StopPlace:") {
			stop := StopPlace{
				ID:   feature.Properties.ID,
				Name: feature.Properties.Name,
				Lat:  feature.Geometry.Coordinates[1], // latitude is second coordinate
				Lon:  feature.Geometry.Coordinates[0], // longitude is first coordinate
			}
			results = append(results, stop)
		}
	}

	if len(results) == 0 {
		return nil, ErrStopPlaceNotFound
	}

	return results, nil
}