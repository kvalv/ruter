package ruter

import "time"

func NextDepartureFrom(stopPlace StopPlace, destinationDisplay string, from time.Time) (*Departure, error) {
	departures, err := DeparturesFrom(stopPlace)
	if err != nil {
		return nil, err
	}

	var nextDeparture *Departure

	for _, departure := range departures {
		if departure.Destination.Name == destinationDisplay && departure.ExpectedDeparture.After(from) {
			if nextDeparture == nil || departure.ExpectedDeparture.Before(nextDeparture.ExpectedDeparture) {
				nextDeparture = &departure
			}
		}
	}

	if nextDeparture == nil {
		return nil, ErrDepartureNotFound
	}

	return nextDeparture, nil
}
