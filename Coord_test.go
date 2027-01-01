package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCoord_NewCoord(t *testing.T) {
	valid := NewCoord(41.534, 111.478)
	if valid.lat != 41.534 {
		t.Error(valid.lat)
	}
	if valid.lng != 111.478 {
		t.Error(valid.lng)
	}

	invalid := NewCoord(100.0, -50.0)
	if invalid.lat != 90.0 {
		t.Error(invalid.lat)
	}
	if invalid.lng != 0 {
		t.Error(invalid.lng)
	}
}

func TestCoord_ToZinc(t *testing.T) {
	assert.Equal(t, NewCoord(41.534, 111.478).ToZinc(), "C(41.534,111.478)")
}

func TestCoord_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewCoord(41.534, 111.478), "{\"_kind\":\"coord\",\"lat\":41.534,\"lng\":111.478}", t)
}

func TestCoord_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewCoord(41.534, 111.478), &Coord{}, t)
}
