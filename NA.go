package haystack

// NA is the value used to indicate not available.
type NA struct {
}

// NewNA creates a new NA object.
func NewNA() NA {
	return NA{}
}

// ToZinc representes the object as: "NA"
func (na NA) ToZinc() string {
	return "NA"
}

// MarshalJSON represents the object as: {"_kind":"na"}
func (na NA) MarshalJSON() ([]byte, error) {
	return []byte(`{"_kind":"na"}`), nil
}

// UnmarshalJSON decodes the Haystack JSON representation of a NA.
func (na *NA) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(NA)
	if !ok {
		return typeError("NA", val)
	}
	*na = typed
	return nil
}
