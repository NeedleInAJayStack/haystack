package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBin_ToZinc(t *testing.T) {
	assert.Equal(t, NewBin("text/plain").ToZinc(), "Bin(\"text/plain\")")
}

func TestBin_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewBin("text/plain"), "{\"_kind\":\"xstr\",\"type\":\"Bin\",\"val\":\"text/plain\"}", t)
}

func TestBin_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewBin("text/plain"), &Bin{}, t)
}
