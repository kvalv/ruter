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

	dep := departures.NextEast()
	if dep == nil {
		t.Logf("Departures: %+v", departures)
		t.Fatal("No westbound departure to Ljabru found")
	}

	if dep.Destination.Name != "Ljabru" {
		t.Errorf("Expected destination 'Ljabru', got '%s'", dep.Destination.Name)
	}

	// ruter_test.go:37: got 2025-11-29 21:41:01 +0100 CET
	expectedTime := time.Date(2025, 11, 29, 22, 18, 0, 0, time.FixedZone("CET", 3600))
	if !dep.ExpectedDeparture.Equal(expectedTime) {
		t.Errorf("Expected first Ljabru departure at %v, got %v", expectedTime, dep.ExpectedDeparture)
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

func TestNextDeparture_NotFound(t *testing.T) {
	r, err := recorder.New("testdata/departures")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Stop()

	http.DefaultClient.Transport = r

	_, err = NextDeparture(Sollerud, "NonExistentDestination")
	if err != ErrDepartureNotFound {
		t.Errorf("Expected ErrDepartureNotFound, got %v", err)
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
		{time.Date(2025, 11, 29, 22, 05, 58, 0, time.FixedZone("CET", 3600)), "Kjelsås", "north"},
		{time.Date(2025, 11, 29, 22, 07, 58, 0, time.FixedZone("CET", 3600)), "Majorstuen", "west"},
		{time.Date(2025, 11, 29, 22, 12, 34, 0, time.FixedZone("CET", 3600)), "Lilleaker", "west"},
		{time.Date(2025, 11, 29, 22, 17, 00, 0, time.FixedZone("CET", 3600)), "Kjelsås", "north"},
		{time.Date(2025, 11, 29, 22, 17, 23, 0, time.FixedZone("CET", 3600)), "Ljabru", "east"},
	}

	if len(departures) != len(expected) {
		t.Fatalf("Expected %d departures, got %d", len(expected), len(departures))
	}

	for i, dep := range departures {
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
