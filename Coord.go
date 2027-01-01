package haystack

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

// Coord models a geographic coordinate as latitude and longitude
type Coord struct {
	lat float64
	lng float64
}

// NewCoord creates a new Coord object. lat/lng are clipped to reasonable values.
func NewCoord(lat float64, lng float64) Coord {
	lat = math.Min(math.Max(lat, -90.0), 90.0)   // Clip to -90 to 90
	lng = math.Min(math.Max(lng, -180.0), 180.0) // Clip to -180 to 180
	return Coord{lat: lat, lng: lng}
}

// Lat returns the latitude.
func (coord Coord) Lat() float64 {
	return coord.lat
}

// Lng returns the longitude.
func (coord Coord) Lng() float64 {
	return coord.lng
}

// ToZinc representes the object as: "C(<lat>,<lng>)"
func (coord Coord) ToZinc() string {
	result := "C("
	result = result + fmt.Sprintf("%g", coord.lat)
	result = result + ","
	result = result + fmt.Sprintf("%g", coord.lng)
	result = result + ")"

	return result
}

// MarshalJSON represents the object as: {"_kind":"coord","lat":<lat>,"lng":<lng>}
func (coord Coord) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string  `json:"_kind"`
		Lat  float64 `json:"lat"`
		Lng  float64 `json:"lng"`
	}{"coord", coord.lat, coord.lng})
}

// UnmarshalJSON decodes the Haystack JSON representation of a Coord.
func (coord *Coord) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Coord)
	if !ok {
		return typeError("Coord", val)
	}
	*coord = typed
	return nil
}

func coordFromJSON(obj map[string]interface{}) (Coord, error) {
	lat, latOk := obj["lat"].(float64)
	lng, lngOk := obj["lng"].(float64)
	if !latOk || !lngOk {
		return Coord{}, errors.New("coord requires numeric 'lat' and 'lng'")
	}
	return NewCoord(lat, lng), nil
}
