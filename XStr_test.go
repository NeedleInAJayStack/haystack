package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestXStr_ToZinc(t *testing.T) {
	assert.Equal(t, NewXStr("Str", "hello world").ToZinc(), "Str(\"hello world\")")
}

func TestXStr_MarhsalJSON(t *testing.T) {
	valTest_MarshalJSON(
		NewXStr("Str", "hello world"),
		"{\"_kind\":\"xstr\",\"type\":\"Str\",\"val\":\"hello world\"}",
		t,
	)
}

func TestXStr_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewXStr("Str", "a:b \"c\""), &XStr{}, t)
}
