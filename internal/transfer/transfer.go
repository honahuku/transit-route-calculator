// Package transfer estimates walking connections between transit stops.
package transfer

import (
	"math"
	"time"
)

// Mode identifies a stop's transit mode.
type Mode string

const (
	Rail Mode = "rail"
	Bus  Mode = "bus"
)

// Stop is a boarding location with coordinates in decimal degrees.
type Stop struct {
	ID        string
	Latitude  float64
	Longitude float64
	Mode      Mode
}

// Duration estimates a transfer between stops no more than 300 metres apart.
// It does not account for walking routes, barriers or actual station layouts.
func Duration(a, b Stop) (time.Duration, bool) {
	if a.ID == "" || b.ID == "" || a.ID == b.ID || !valid(a) || !valid(b) {
		return 0, false
	}
	const radians = math.Pi / 180
	const earthRadius = 6371000
	lat1, lat2 := a.Latitude*radians, b.Latitude*radians
	dlat := (b.Latitude - a.Latitude) * radians
	dlon := (b.Longitude - a.Longitude) * radians
	h := math.Pow(math.Sin(dlat/2), 2) + math.Cos(lat1)*math.Cos(lat2)*math.Pow(math.Sin(dlon/2), 2)
	distance := 2 * earthRadius * math.Asin(math.Sqrt(math.Min(1, h)))
	if distance > 300 {
		return 0, false
	}
	minutes := math.Ceil(distance / 80)
	if a.Mode == Rail || b.Mode == Rail {
		minutes += 5
	} else if minutes < 2 {
		minutes = 2
	}
	return time.Duration(minutes) * time.Minute, true
}

func valid(s Stop) bool {
	return (s.Mode == Rail || s.Mode == Bus) &&
		!math.IsNaN(s.Latitude) && !math.IsNaN(s.Longitude) &&
		s.Latitude >= -90 && s.Latitude <= 90 &&
		s.Longitude >= -180 && s.Longitude <= 180 &&
		(s.Latitude != 0 || s.Longitude != 0)
}
