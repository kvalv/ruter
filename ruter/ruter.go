package ruter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type StopPlace struct {
	ID       string
	Name     string
	Alias    string
	Lat, Lon float64
}

var (
	GraphQLURI = "https://api.entur.io/journey-planner/v3/graphql"

	// Common stop places
	Sollerud = StopPlace{
		ID:    "NSR:StopPlace:6472",
		Name:  "Sollerud",
		Alias: "home",
		Lat:   59.921017,
		Lon:   10.643158,
	}

	Ljabru = StopPlace{
		ID:    "NSR:StopPlace:3870",
		Name:  "Ljabru",
		Alias: "Ljabru",
		Lat:   59.854084,
		Lon:   10.800381,
	}

	Lilleaker = StopPlace{
		ID:    "NSR:StopPlace:6477",
		Name:  "Lilleaker",
		Alias: "Lilleaker",
		Lat:   59.920865,
		Lon:   10.635063,
	}

	OvreSlottsgate = StopPlace{
		ID:    "NSR:StopPlace:61633",
		Name:  "Øvre Slottsgate",
		Alias: "work",
		Lat:   59.911798,
		Lon:   10.741697,
	}

	// Add more as needed
	KnownStopPlaces = []StopPlace{
		Sollerud,
		Ljabru,
		Lilleaker,
		OvreSlottsgate,
	}
)

type Departure struct {
	From              StopPlace
	Destination       StopPlace
	ExpectedDeparture time.Time
}

func (d Departure) GoingWest() bool {
	return d.Destination.Lon < d.From.Lon
}
func (d Departure) GoingEast() bool {
	return d.Destination.Lon > d.From.Lon
}
func (d Departure) GoingNorth() bool {
	return d.Destination.Lat > d.From.Lat
}
func (d Departure) GoingSouth() bool {
	return d.Destination.Lat < d.From.Lat
}

type Departures []Departure

func (d Departures) NextWest() *Departure {
	now := time.Now()
	for _, dep := range d {
		if dep.GoingWest() && dep.ExpectedDeparture.After(now) {
			return &dep
		}
	}
	return nil
}
func (d Departures) NextEast() *Departure {
	now := time.Now()
	for _, dep := range d {
		if dep.GoingEast() && dep.ExpectedDeparture.After(now) {
			return &dep
		}
	}
	return nil
}
func (d Departures) NextNorth() *Departure {
	now := time.Now()
	for _, dep := range d {
		if dep.GoingNorth() && dep.ExpectedDeparture.After(now) {
			return &dep
		}
	}
	return nil
}
func (d Departures) NextSouth() *Departure {
	now := time.Now()
	for _, dep := range d {
		if dep.GoingSouth() && dep.ExpectedDeparture.After(now) {
			return &dep
		}
	}
	return nil
}

// Matches a stop place by ID, name, or alias (in that order)
func FindStopPlaceByName(name string) (*StopPlace, error) {
	name = strings.ToLower(strings.TrimSpace(name))

	// First priority: search by ID
	for _, stop := range KnownStopPlaces {
		if strings.ToLower(stop.ID) == name {
			return &stop, nil
		}
	}

	// Second priority: search by name
	for _, stop := range KnownStopPlaces {
		if strings.ToLower(stop.Name) == name {
			return &stop, nil
		}
	}

	// Third priority: search by alias
	for _, stop := range KnownStopPlaces {
		if strings.ToLower(stop.Alias) == name {
			return &stop, nil
		}
	}

	// Fallback to geocoder if not found in known places
	return &StopPlace{}, ErrStopPlaceNotFound
}

func DeparturesFrom(stop StopPlace) (Departures, error) {
	query := `
		query ($id: String!) {
			stopPlace(id: $id) {
				name
				id
				estimatedCalls {
					expectedDepartureTime
					destinationDisplay {
						frontText
					}
					requestStop
					serviceJourney {
						line {
							publicCode
							transportMode
							quays {
								latitude
								longitude
								id
								name(language: "NO")
								publicCode
							}
						}
						directionType
						id
					}
					quay {
						latitude
						longitude
					}
				}
			}
		}
	`

	reqBody := graphQLRequest{
		Query: query,
		Variables: map[string]any{
			"id": string(stop.ID),
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := http.Post(GraphQLURI, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	var gqlResp graphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", gqlResp.Errors)
	}

	departures := make([]Departure, 0, len(gqlResp.Data.StopPlace.EstimatedCalls))
	for _, call := range gqlResp.Data.StopPlace.EstimatedCalls {
		departureTime, err := time.Parse(time.RFC3339, call.ExpectedDepartureTime)
		if err != nil {
			continue
		}

		// Use DestinationDisplay.FrontText as destination name
		destinationName := call.DestinationDisplay.FrontText

		// Find the matching quay for this destination
		var destination StopPlace
		found := false
		for _, quay := range call.ServiceJourney.Line.Quays {
			if quay.Name == destinationName {
				destination = StopPlace{
					ID:   quay.ID,
					Name: quay.Name,
					Lat:  quay.Latitude,
					Lon:  quay.Longitude,
				}
				found = true
				break
			}
		}

		if !found {
			// Fallback to using just the name from destinationDisplay
			destination = StopPlace{
				Name: destinationName,
			}
		}

		departure := Departure{
			From:              stop,
			Destination:       destination,
			ExpectedDeparture: departureTime,
		}
		departures = append(departures, departure)
	}

	return departures, nil
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type graphQLResponse struct {
	Data   stopPlaceData `json:"data"`
	Errors []any         `json:"errors,omitempty"`
}

type stopPlaceData struct {
	StopPlace stopPlaceResponse `json:"stopPlace"`
}

type stopPlaceResponse struct {
	Name           string          `json:"name"`
	ID             string          `json:"id"`
	EstimatedCalls []estimatedCall `json:"estimatedCalls"`
}

type estimatedCall struct {
	ExpectedDepartureTime string             `json:"expectedDepartureTime"`
	DestinationDisplay    destinationDisplay `json:"destinationDisplay"`
	RequestStop           bool               `json:"requestStop"`
	ServiceJourney        serviceJourney     `json:"serviceJourney"`
	Quay                  quay               `json:"quay"`
}

type destinationDisplay struct {
	FrontText string `json:"frontText"`
}

type serviceJourney struct {
	Line          line   `json:"line"`
	DirectionType string `json:"directionType"`
	ID            string `json:"id"`
}

type line struct {
	PublicCode    string `json:"publicCode"`
	TransportMode string `json:"transportMode"`
	Quays         []quay `json:"quays"`
}

type quay struct {
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	PublicCode string  `json:"publicCode"`
}

/*
query ($id: String!) {
  stopPlace(id: $id) {
    name
    id
    estimatedCalls {
      expectedDepartureTime
      destinationDisplay {
        frontText
      }
      requestStop
      serviceJourney {
        line {
          publicCode
          transportMode
          quays {
            latitude
            longitude
            id
            name(language: "NO")
            publicCode
          }
        }
        directionType
        id
      }
      quay {
        latitude
        longitude
      }
    }
  }
}
{
  "id": "NSR:StopPlace:6472"
}
*/
