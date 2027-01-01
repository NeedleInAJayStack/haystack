package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNA_ToZinc(t *testing.T) {
	assert.Equal(t, NewNA().ToZinc(), "NA")
}

func TestNA_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewNA(), "{\"_kind\":\"na\"}", t)
}

func TestNA_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewNA(), &NA{}, t)
}
