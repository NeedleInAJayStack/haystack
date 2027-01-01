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

	western := NewCoord(37.545, -77.449)
	assert.Equal(t, -77.449, western.lng)

	invalid := NewCoord(100.0, -200.0)
	assert.Equal(t, 90.0, invalid.lat)
	assert.Equal(t, -180.0, invalid.lng)
	assert.Equal(t, 180.0, NewCoord(0, 200.0).lng)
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
