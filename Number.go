package haystack

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

// Number wraps a 64-bit floating point number and unit name.
type Number struct {
	val  float64
	unit string
}

// NewNumber creates a new Number. For unitless numbers, use an empty string unit: ""
func NewNumber(val float64, unit string) Number {
	return Number{val: val, unit: unit}
}

// Inf returns a positive infinity number
func Inf() Number {
	return NewNumber(math.Inf(1), "")
}

// NegInf returns a negative infinity number
func NegInf() Number {
	return NewNumber(math.Inf(-1), "")
}

// NaN returns a not-a-number number
func NaN() Number {
	return NewNumber(math.NaN(), "")
}

// Float returns the numerical value
func (number Number) Float() float64 {
	return number.val
}

// Unit returns the unit symbol
func (number Number) Unit() string {
	return number.unit
}

// ToZinc representes the object as: "<val>[unit]"
func (number Number) ToZinc() string {
	return number.toStr(false)
}

// MarshalJSON represents unitless finite numbers as a JSON number, and all others as:
// {"_kind":"number","val":<val>,["unit":<unit>]}
func (number Number) MarshalJSON() ([]byte, error) {
	special := math.IsInf(number.val, 0) || math.IsNaN(number.val)
	if !special && number.unit == "" {
		return json.Marshal(number.val)
	}

	var val interface{} = number.val
	if special {
		val = number.toStr(false)
	}
	return json.Marshal(struct {
		Kind string      `json:"_kind"`
		Val  interface{} `json:"val"`
		Unit string      `json:"unit,omitempty"`
	}{"number", val, number.unit})
}

// UnmarshalJSON decodes the Haystack JSON representation of a Number.
func (number *Number) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Number)
	if !ok {
		return typeError("Number", val)
	}
	*number = typed
	return nil
}

func numberFromJSON(obj map[string]interface{}) (Number, error) {
	unit, err := optionalStringField(obj, "unit")
	if err != nil {
		return Number{}, err
	}
	switch val := obj["val"].(type) {
	case float64:
		return NewNumber(val, unit), nil
	case string:
		switch val {
		case "INF":
			return NewNumber(math.Inf(1), unit), nil
		case "-INF":
			return NewNumber(math.Inf(-1), unit), nil
		case "NaN":
			return NewNumber(math.NaN(), unit), nil
		}
	}
	return Number{}, errors.New("number requires a numeric 'val', \"INF\", \"-INF\", or \"NaN\"")
}
func (number Number) toStr(spaceBeforeUnit bool) string {
	if math.IsInf(number.val, 1) {
		return "INF"
	} else if math.IsInf(number.val, -1) {
		return "-INF"
	} else if math.IsNaN(number.val) {
		return "NaN"
	} else {
		result := fmt.Sprintf("%g", number.val)

		if number.unit != "" {
			if spaceBeforeUnit {
				result = result + " "
			}
			result = result + number.unit
		}
		return result
	}
}
