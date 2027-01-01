package haystack

import "encoding/json"

// Bool models a boolean for true/false tag values.
type Bool struct {
	val bool
}

// NewBool creates a new Bool object.
func NewBool(val bool) Bool {
	return Bool{
		val: val,
	}
}

// ToBool returns the value of this object as a Go bool
func (b Bool) ToBool() bool {
	return b.val
}

// ToZinc representes the object as: "T" or "F"
func (b Bool) ToZinc() string {
	if b.ToBool() {
		return "T"
	}
	return "F"
}

// MarshalJSON represents the object as: "true" or "false"
func (b Bool) MarshalJSON() ([]byte, error) {
	return json.Marshal(b.ToBool())
}

// UnmarshalJSON decodes the Haystack JSON representation of a Bool.
func (b *Bool) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Bool)
	if !ok {
		return typeError("Bool", val)
	}
	*b = typed
	return nil
}
