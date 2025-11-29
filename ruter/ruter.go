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

	Solli = StopPlace{
		ID:    "NSR:StopPlace:4281",
		Name:  "Solli",
		Alias: "solli",
		Lat:   59.914820,
		Lon:   10.718646,
	}

	// Add more as needed
	KnownStopPlaces = []StopPlace{
		Sollerud,
		Ljabru,
		Lilleaker,
		OvreSlottsgate,
		Solli,
	}
)

type Departure struct {
	From              StopPlace
	Destination       StopPlace
	ExpectedDeparture time.Time
	Realtime          bool
	Notices           []string
	NextStops         []StopPlace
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
	for _, dep := range d {
		if dep.GoingWest() {
			return &dep
		}
	}
	return nil
}
func (d Departures) NextEast() *Departure {
	for _, dep := range d {
		if dep.GoingEast() {
			return &dep
		}
	}
	return nil
}
func (d Departures) NextNorth() *Departure {
	for _, dep := range d {
		if dep.GoingNorth() {
			return &dep
		}
	}
	return nil
}
func (d Departures) NextSouth() *Departure {
	for _, dep := range d {
		if dep.GoingSouth() {
			return &dep
		}
	}
	return nil
}

// Matches a stop place by ID, name, or alias (in that order)
func FindStop(name string) (*StopPlace, error) {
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
				estimatedCalls(numberOfDepartures: 12) {
					expectedDepartureTime
					destinationDisplay {
						frontText
					}
					quay {
						latitude
						longitude
					}
					realtime
					notices {
						id
						publicCode
						text
					}
					cancellation
					serviceJourney {
						line {
							publicCode
							transportMode
							notices {
								text
							}
							id
							journeyPatterns {
								quays {
									stopPlace {
										latitude
										longitude
										id
										name(language: "NO")
									}
								}
							}
						}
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

		// Find the matching stop place for this destination from journey patterns
		var destination StopPlace
		var nextStops []StopPlace
		found := false

		for _, journeyPattern := range call.ServiceJourney.Line.JourneyPatterns {
			// Find our current stop position in this journey pattern
			currentStopIndex := -1
			destinationIndex := -1

			for i, quay := range journeyPattern.Quays {
				if quay.StopPlace.Name == stop.Name || quay.StopPlace.ID == stop.ID {
					currentStopIndex = i
				}
				if quay.StopPlace.Name == destinationName {
					destinationIndex = i
					destination = StopPlace{
						ID:   quay.StopPlace.ID,
						Name: quay.StopPlace.Name,
						Lat:  quay.StopPlace.Latitude,
						Lon:  quay.StopPlace.Longitude,
					}
				}
			}

			// If we found both current stop and destination in this pattern
			if currentStopIndex >= 0 && destinationIndex >= 0 {
				// Handle both directions: forward (currentStopIndex < destinationIndex) and reverse
				if currentStopIndex < destinationIndex {
					// Forward direction: extract stops from current+1 to destination
					for i := currentStopIndex + 1; i <= destinationIndex; i++ {
						quay := journeyPattern.Quays[i]
						nextStops = append(nextStops, StopPlace{
							ID:   quay.StopPlace.ID,
							Name: quay.StopPlace.Name,
							Lat:  quay.StopPlace.Latitude,
							Lon:  quay.StopPlace.Longitude,
						})
					}
				} else if currentStopIndex > destinationIndex {
					// Reverse direction: extract stops from current-1 down to destination
					for i := currentStopIndex - 1; i >= destinationIndex; i-- {
						quay := journeyPattern.Quays[i]
						nextStops = append(nextStops, StopPlace{
							ID:   quay.StopPlace.ID,
							Name: quay.StopPlace.Name,
							Lat:  quay.StopPlace.Latitude,
							Lon:  quay.StopPlace.Longitude,
						})
					}
				}
				// If currentStopIndex == destinationIndex, we're already at destination (no next stops)
				found = true
				break
			}
		}

		var notices []string
		for _, notice := range call.ServiceJourney.Line.Notices {
			notices = append(notices, notice.Text)
		}
		for _, notice := range call.Notices {
			notices = append(notices, notice.Text)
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
			Realtime:          call.Realtime,
			Notices:           notices,
			NextStops:         nextStops,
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
	ServiceJourney        serviceJourney     `json:"serviceJourney"`
	Quay                  quay               `json:"quay"`
	Realtime              bool               `json:"realtime"`
	Notices               []notice           `json:"notices"`
	Cancellation          bool               `json:"cancellation"`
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
	PublicCode      string           `json:"publicCode"`
	TransportMode   string           `json:"transportMode"`
	Notices         []notice         `json:"notices"`
	ID              string           `json:"id"`
	JourneyPatterns []journeyPattern `json:"journeyPatterns"`
}

type journeyPattern struct {
	Quays []journeyPatternQuay `json:"quays"`
}

type journeyPatternQuay struct {
	StopPlace journeyPatternStopPlace `json:"stopPlace"`
}

type journeyPatternStopPlace struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	ID        string  `json:"id"`
	Name      string  `json:"name"`
}

type quay struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type stopPlace struct {
	ID string `json:"id"`
}

type notice struct {
	Text string `json:"text"`
}

/*
query ($id: String!) {
  stopPlace(id: $id) {
    name
    id
    estimatedCalls(numberOfDepartures: 12) {
      expectedDepartureTime
      destinationDisplay {
        frontText
      }
      quay {
        latitude
        longitude
      }
      realtime
      notices {
        id
        publicCode
        text
      }
      cancellation
      serviceJourney {
        line {
          publicCode
          transportMode
          notices {
            text
          }
          id
          journeyPatterns {
            quays {
              stopPlace {
                latitude
                longitude
                id
                name(language: "NO")
              }
            }
          }
        }
      }
    }
  }
}
{
  "id": "NSR:StopPlace:6472"
}
*/
