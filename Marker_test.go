package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarker_ToZinc(t *testing.T) {
	assert.Equal(t, NewMarker().ToZinc(), "M")
}

func TestMarker_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewMarker(), "{\"_kind\":\"marker\"}", t)
}

func TestRemove_ToZinc(t *testing.T) {
	assert.Equal(t, NewRemove().ToZinc(), "R")
}

func TestRemove_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewRemove(), "{\"_kind\":\"remove\"}", t)
}

func TestMarker_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewMarker(), &Marker{}, t)
}

func TestRemove_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewRemove(), &Remove{}, t)
}
