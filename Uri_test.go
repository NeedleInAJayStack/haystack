package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUri_ToZinc(t *testing.T) {
	assert.Equal(t, NewUri("http://www.project-haystack.org").ToZinc(), "`http://www.project-haystack.org`")
}

func TestUri_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(
		NewUri("http://www.project-haystack.org"),
		"{\"_kind\":\"uri\",\"val\":\"http://www.project-haystack.org\"}",
		t,
	)
}

func TestUri_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewUri("http://www.project-haystack.org"), &Uri{}, t)
}
