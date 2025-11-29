package ruter

import "time"

func NextDeparture(stopPlace StopPlace, destinationDisplay string) (*Departure, error) {
	return NextDepartureFrom(stopPlace, destinationDisplay, time.Now())
}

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

func NextDepartureByName(locationName string, destinationDisplay string) (*Departure, error) {
	stopPlace, err := FindStopPlace(locationName)
	if err != nil {
		return nil, err
	}

	return NextDeparture(stopPlace, destinationDisplay)
}

func NextDepartureByNameFrom(locationName string, destinationDisplay string, from time.Time) (*Departure, error) {
	stopPlace, err := FindStopPlace(locationName)
	if err != nil {
		return nil, err
	}

	return NextDepartureFrom(stopPlace, destinationDisplay, from)
}
