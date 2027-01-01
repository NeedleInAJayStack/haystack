package haystack

// Marker is the value for a marker tag.
type Marker struct {
}

// NewMarker creates a new Marker object.
func NewMarker() Marker {
	return Marker{}
}

// ToZinc representes the object as: "M"
func (marker Marker) ToZinc() string {
	return "M"
}

// MarshalJSON represents the object as: {"_kind":"marker"}
func (marker Marker) MarshalJSON() ([]byte, error) {
	return []byte(`{"_kind":"marker"}`), nil
}

// UnmarshalJSON decodes the Haystack JSON representation of a Marker.
func (marker *Marker) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Marker)
	if !ok {
		return typeError("Marker", val)
	}
	*marker = typed
	return nil
}

// Remove is the value used to indicate a tag remove.
type Remove struct {
}

// NewRemove creates a new Remove object.
func NewRemove() Remove {
	return Remove{}
}

// ToZinc representes the object as: "R"
func (remove Remove) ToZinc() string {
	return "R"
}

// MarshalJSON represents the object as: {"_kind":"remove"}
func (remove Remove) MarshalJSON() ([]byte, error) {
	return []byte(`{"_kind":"remove"}`), nil
}

// UnmarshalJSON decodes the Haystack JSON representation of a Remove.
func (remove *Remove) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Remove)
	if !ok {
		return typeError("Remove", val)
	}
	*remove = typed
	return nil
}
