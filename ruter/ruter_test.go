package ruter

import (
	"net/http"
	"testing"
	"time"

	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

func TestDepartures(t *testing.T) {
	r, err := recorder.New("testdata/departures")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()

	http.DefaultClient.Transport = r

	departures, err := DeparturesFrom(Sollerud)
	if err != nil {
		t.Fatalf("Failed to get departures: %v", err)
	}

	// Find the first Ljabru departure in our recorded data
	var ljabrudep *Departure
	for _, dep := range departures {
		if dep.Destination.Name == "Ljabru" {
			ljabrudep = &dep
			break
		}
	}
	if ljabrudep == nil {
		t.Logf("Departures: %+v", departures)
		t.Fatal("No departure to Ljabru found")
	}

	expectedTime := time.Date(2025, 11, 29, 23, 58, 0, 0, time.FixedZone("CET", 3600))
	if !ljabrudep.ExpectedDeparture.Equal(expectedTime) {
		t.Errorf("Expected first Ljabru departure at %v, got %v", expectedTime, ljabrudep.ExpectedDeparture)
	}

	// Check NextStops
	if len(ljabrudep.NextStops) == 0 {
		t.Fatal("Expected NextStops to contain stops, but got 0 stops")
	}

	// First next stop should be Furulund
	if ljabrudep.NextStops[0].Name != "Furulund" {
		t.Errorf("Expected first next stop to be Furulund, got %s", ljabrudep.NextStops[0].Name)
	}

	// Last next stop should be Ljabru (the destination)
	lastStop := ljabrudep.NextStops[len(ljabrudep.NextStops)-1]
	if lastStop.Name != "Ljabru" {
		t.Errorf("Expected last next stop to be Ljabru, got %s", lastStop.Name)
	}
}

func TestNextDeparture(t *testing.T) {
	t.Skip()
	r, err := recorder.New("testdata/departures")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()

	http.DefaultClient.Transport = r

	// Use a reference time before the first departure to test the NextDepartureFrom function
	referenceTime := time.Date(2025, 11, 29, 20, 30, 0, 0, time.FixedZone("CET", 3600))
	departure, err := NextDepartureFrom(Sollerud, "Ljabru", referenceTime)
	if err != nil {
		t.Fatalf("Failed to get next departure: %v", err)
	}

	expectedTime := time.Date(2025, 11, 29, 20, 38, 0, 0, time.FixedZone("CET", 3600))
	if !departure.ExpectedDeparture.Equal(expectedTime) {
		t.Errorf("Expected next Ljabru departure at %v, got %v", expectedTime, departure.ExpectedDeparture)
	}

	if departure.Destination.Name != "Ljabru" {
		t.Errorf("Expected destination 'Ljabru', got '%s'", departure.Destination.Name)
	}
}

func TestDeparturesFromWork(t *testing.T) {
	r, err := recorder.New("testdata/departures_work")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()

	http.DefaultClient.Transport = r

	departures, err := DeparturesFrom(OvreSlottsgate)
	if err != nil {
		t.Fatalf("Failed to get departures: %v", err)
	}

	expected := []struct {
		timestamp time.Time
		dest      string
		dir       string
	}{
		{time.Date(2025, 11, 29, 23, 42, 27, 0, time.FixedZone("CET", 3600)), "Ljabru", "east"},
		{time.Date(2025, 11, 29, 23, 46, 11, 0, time.FixedZone("CET", 3600)), "Majorstuen", "west"},
		{time.Date(2025, 11, 29, 23, 46, 40, 0, time.FixedZone("CET", 3600)), "Kjelsås", "east"},
		{time.Date(2025, 11, 29, 23, 53, 22, 0, time.FixedZone("CET", 3600)), "Lilleaker", "west"},
		{time.Date(2025, 11, 29, 23, 56, 57, 0, time.FixedZone("CET", 3600)), "Ljabru", "east"},
	}

	if len(departures) < len(expected) {
		t.Fatalf("Expected at least %d departures, got %d", len(expected), len(departures))
	}

	for i, dep := range departures[:len(expected)] {
		if !dep.ExpectedDeparture.Equal(expected[i].timestamp) {
			t.Errorf("Departure %d: expected timestamp %v, got %v", i, expected[i].timestamp, dep.ExpectedDeparture)
		}
		if dep.Destination.Name != expected[i].dest {
			t.Errorf("Departure %d: expected destination '%s', got '%s'", i, expected[i].dest, dep.Destination.Name)
		}
		switch expected[i].dir {
		case "west":
			if !dep.GoingWest() {
				t.Errorf("Departure %d: expected to be going west, but it's not", i)
			}
		case "north":
			if !dep.GoingNorth() {
				t.Errorf("Departure %d: expected to be going north, but it's not", i)
			}
		case "east":
			if !dep.GoingEast() {
				t.Errorf("Departure %d: expected to be going east, but it's not", i)
			}
		case "south":
			if !dep.GoingSouth() {
				t.Errorf("Departure %d: expected to be going south, but it's not", i)
			}
		default:
			t.Errorf("Departure %d: unknown expected direction '%s'", i, expected[i].dir)
		}
	}
}
