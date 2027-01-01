package haystack

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNumber_ToZinc(t *testing.T) {
	assert.Equal(t, NewNumber(100.457, "").ToZinc(), "100.457")
	assert.Equal(t, NewNumber(100.457, "kWh").ToZinc(), "100.457kWh")
	assert.Equal(t, Inf().ToZinc(), "INF")
	assert.Equal(t, NegInf().ToZinc(), "-INF")
	assert.Equal(t, NaN().ToZinc(), "NaN")
}

func TestNumber_MarshalJSON(t *testing.T) {
	valTest_MarshalJSON(NewNumber(100.457, ""), "100.457", t)
	valTest_MarshalJSON(NewNumber(100.457, "kWh"), "{\"_kind\":\"number\",\"val\":100.457,\"unit\":\"kWh\"}", t)
	valTest_MarshalJSON(Inf(), "{\"_kind\":\"number\",\"val\":\"INF\"}", t)
	valTest_MarshalJSON(NegInf(), "{\"_kind\":\"number\",\"val\":\"-INF\"}", t)
	valTest_MarshalJSON(NaN(), "{\"_kind\":\"number\",\"val\":\"NaN\"}", t)
}

func TestNumber_UnmarshalJSON(t *testing.T) {
	for _, number := range []Number{NewNumber(100.457, ""), NewNumber(100.457, "kWh"), Inf(), NegInf()} {
		valTest_RoundTrip(number, &Number{}, t)
	}

	var nan Number
	assert.NoError(t, json.Unmarshal([]byte(`{"_kind":"number","val":"NaN"}`), &nan))
	assert.Equal(t, "NaN", nan.ToZinc())
}
