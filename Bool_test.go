package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBool_ToZinc(t *testing.T) {
	assert.Equal(t, NewBool(true).ToZinc(), "T")
	assert.Equal(t, NewBool(false).ToZinc(), "F")
}

func TestBool_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewBool(true), "true", t)
	valTest_MarshalJSON(NewBool(false), "false", t)
}

func TestBool_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewBool(true), &Bool{}, t)
}
