package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStr_ToZinc(t *testing.T) {
	assert.Equal(t, NewStr("hello world").ToZinc(), "\"hello world\"")
	assert.Equal(t, NewStr("this 1s A #more \n complex \\one").ToZinc(), "\"this 1s A #more \\n complex \\\\one\"")
}

func TestStr_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewStr("hello world"), "\"hello world\"", t)
	valTest_MarshalJSON(NewStr("https://project-haystack.org/"), "\"https://project-haystack.org/\"", t)
}

func TestStr_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewStr("n:5"), &Str{}, t)
}
