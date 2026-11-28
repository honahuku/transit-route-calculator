package transfer

import (
	"math"
	"testing"
	"time"
)

func TestCandidateUsesNearbyStopsAcrossModes(t *testing.T) {
	train := Stop{ID: "train:1", Latitude: 35.697957, Longitude: 139.707434, Mode: Rail}
	bus := Stop{ID: "bus:1", Latitude: 35.697191, Longitude: 139.707198, Mode: Bus}
	duration, ok := Duration(train, bus)
	if !ok || duration < 5*time.Minute {
		t.Fatalf("nearby transfer = %v, %v", duration, ok)
	}
}

func TestCandidateExcludesDistantStops(t *testing.T) {
	a := Stop{ID: "train:1", Latitude: 35.697957, Longitude: 139.707434, Mode: Rail}
	b := Stop{ID: "bus:1", Latitude: 35.71, Longitude: 139.71, Mode: Bus}
	if _, ok := Duration(a, b); ok {
		t.Fatal("distant stops were connected")
	}
}

func TestCandidateRequiresValidDistinctStops(t *testing.T) {
	a := Stop{ID: "bus:1", Latitude: 35.6, Longitude: 139.7, Mode: Bus}
	for _, b := range []Stop{
		a,
		{ID: "bus:2", Latitude: 0, Longitude: 0, Mode: Bus},
		{ID: "bus:3", Latitude: 35.6, Longitude: 139.7},
		{ID: "bus:4", Latitude: math.NaN(), Longitude: 139.7, Mode: Bus},
	} {
		if _, ok := Duration(a, b); ok {
			t.Errorf("invalid transfer accepted: %+v", b)
		}
	}
}

func TestRailTransferAddsStationTime(t *testing.T) {
	a := Stop{ID: "train:1", Latitude: 35.6, Longitude: 139.7, Mode: Rail}
	b := Stop{ID: "train:2", Latitude: 35.6, Longitude: 139.7, Mode: Rail}
	duration, ok := Duration(a, b)
	if !ok || duration != 5*time.Minute {
		t.Fatalf("transfer = %v, %v; want 5m", duration, ok)
	}
}

func TestBusTransferHasMinimumTime(t *testing.T) {
	a := Stop{ID: "bus:1", Latitude: 35.6, Longitude: 139.7, Mode: Bus}
	b := Stop{ID: "bus:2", Latitude: 35.6, Longitude: 139.7, Mode: Bus}
	duration, ok := Duration(a, b)
	if !ok || duration != 2*time.Minute {
		t.Fatalf("transfer = %v, %v; want 2m", duration, ok)
	}
}
