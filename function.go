package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
	"github.com/kvalv/ruter/ruter"
)

func init() {
	functions.HTTP("RuterDeparture", RuterDeparture)
}

// RuterDeparture is the HTTP Cloud Function entry point
func RuterDeparture(w http.ResponseWriter, r *http.Request) {
	setupLogger()

	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight OPTIONS request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameters
	query := r.URL.Query()
	src := query.Get("source")
	dest := query.Get("destination")

	if src == "" || dest == "" {
		errorResponse(w, "Missing required parameters 'source' and 'destination'", http.StatusBadRequest)
		return
	}

	// URL decode parameters
	src, err := url.QueryUnescape(src)
	if err != nil {
		errorResponse(w, "Invalid source parameter", http.StatusBadRequest)
		return
	}
	dest, err = url.QueryUnescape(dest)
	if err != nil {
		errorResponse(w, "Invalid destination parameter", http.StatusBadRequest)
		return
	}

	// Find source stop
	stop, err := ruter.FindStop(src)
	if err != nil {
		errorResponse(w, fmt.Sprintf("Source stop '%s' not found", src), http.StatusNotFound)
		return
	}

	// Find target stop
	target, err := ruter.FindStop(dest)
	if err != nil {
		// Try directional search for dest
		departures, err := ruter.DeparturesFrom(*stop)
		if err != nil {
			errorResponse(w, "Failed to get departures", http.StatusInternalServerError)
			return
		}

		var match *ruter.Departure
		switch dest {
		case "west":
			match = departures.NextWest()
		case "east":
			match = departures.NextEast()
		case "north":
			match = departures.NextNorth()
		case "south":
			match = departures.NextSouth()
		default:
			errorResponse(w, fmt.Sprintf("Destination '%s' not found", dest), http.StatusNotFound)
			return
		}

		if match == nil {
			errorResponse(w, "No departure found", http.StatusNotFound)
			return
		}

		successResponse(w, match)
		return
	}

	// Get departures from source
	departures, err := ruter.DeparturesFrom(*stop)
	if err != nil {
		errorResponse(w, "Failed to get departures", http.StatusInternalServerError)
		return
	}

	// Find departure to target
	var match *ruter.Departure
	for _, dep := range departures {
		if dep.Destination.Name == target.Name {
			match = &dep
			break
		}
		// Check next stops
		for _, st := range dep.NextStops {
			if st.ID == target.ID || st.Name == target.Name {
				match = &dep
				break
			}
		}
		if match != nil {
			break
		}
	}

	if match == nil {
		errorResponse(w, "No departure found", http.StatusNotFound)
		return
	}

	successResponse(w, match)
}

func errorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.WriteHeader(statusCode)
	response := map[string]interface{}{
		"error": message,
	}
	json.NewEncoder(w).Encode(response)
}

func successResponse(w http.ResponseWriter, departure *ruter.Departure) {
	response := map[string]interface{}{
		"departure":                departure.ExpectedDeparture.Format("2006-01-02T15:04:05Z07:00"),
		"departure_human_readable": departure.ExpectedDeparture.Format("15:04"),
		"realtime":                 departure.Realtime,
		"notes":                    departure.Notices,
	}
	if response["notes"] == nil {
		response["notes"] = []string{}
	}
	json.NewEncoder(w).Encode(response)
}