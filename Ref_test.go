package haystack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRef_ToZinc(t *testing.T) {
	assert.Equal(t, NewRef("123-abc", "").ToZinc(), "@123-abc")
	assert.Equal(t, NewRef("123-abc", "Name").ToZinc(), "@123-abc \"Name\"")
}

func TestRef_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewRef("123-abc", ""), "{\"_kind\":\"ref\",\"val\":\"123-abc\"}", t)
	valTest_MarshalJSON(NewRef("123-abc", "Name"), "{\"_kind\":\"ref\",\"val\":\"123-abc\",\"dis\":\"Name\"}", t)
}

func TestRef_UnmarshalJSON(t *testing.T) {
	valTest_RoundTrip(NewRef("123-abc", ""), &Ref{}, t)
	valTest_RoundTrip(NewRef("123-abc", `A "quoted" name`), &Ref{}, t)
}
