package haystack

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func valTest_MarshalJSON(val Val, expected string, t *testing.T) {
	bytes, marshalErr := val.MarshalJSON()
	if marshalErr != nil {
		t.Error(marshalErr)
	}
	actual := string(bytes)
	assert.Equal(t, actual, expected)
}

// valTest_RoundTrip checks that val survives encoding and decoding into target, a pointer to its type.
func valTest_RoundTrip(val Val, target interface{}, t *testing.T) {
	bytes, err := json.Marshal(val)
	assert.NoError(t, err)
	assert.NoError(t, json.Unmarshal(bytes, target))
	assert.Equal(t, val, reflect.ValueOf(target).Elem().Interface())
}
