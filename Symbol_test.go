package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSymbol_ToZinc(t *testing.T) {
	assert.Equal(t, NewSymbol("foo").ToZinc(), "^foo")
}

func TestSymbol_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewSymbol("foo"), "{\"_kind\":\"symbol\",\"val\":\"foo\"}", t)
}

func TestSymbol_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewSymbol("foo"), &Symbol{}, t)
}
