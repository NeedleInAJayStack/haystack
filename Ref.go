package haystack

import "encoding/json"

// Ref wraps a string reference identifier and display name.
type Ref struct {
	id  string
	dis string // Optional
}

// NewRef creates a new Ref. For display-less refs, use an empty string dis: ""
func NewRef(id string, dis string) Ref {
	return Ref{id: id, dis: dis}
}

// Id returns the ref identifier
func (ref Ref) Id() string {
	return ref.id
}

// Dis returns the ref display string
func (ref Ref) Dis() string {
	return ref.dis
}

// ToZinc representes the object as: "@<id> \"[dis]\""
func (ref Ref) ToZinc() string {
	result := "@" + ref.id
	if ref.dis != "" {
		dis := Str{val: ref.dis}
		result = result + " " + dis.ToZinc()
	}
	return result
}

// MarshalJSON represents the object as: {"_kind":"ref","val":<id>,["dis":<dis>]}
func (ref Ref) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"_kind"`
		Val  string `json:"val"`
		Dis  string `json:"dis,omitempty"`
	}{"ref", ref.id, ref.dis})
}

// UnmarshalJSON decodes the Haystack JSON representation of a Ref.
func (ref *Ref) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Ref)
	if !ok {
		return typeError("Ref", val)
	}
	*ref = typed
	return nil
}

func refFromJSON(obj map[string]interface{}) (Ref, error) {
	id, err := stringField(obj, "val")
	if err != nil {
		return Ref{}, err
	}
	dis, err := optionalStringField(obj, "dis")
	return NewRef(id, dis), err
}
func IsIdChar(char rune) bool {
	return ('a' <= char && char <= 'z') ||
		('A' <= char && char <= 'Z') ||
		('0' <= char && char <= '9') ||
		char == '_' ||
		char == ':' ||
		char == '-' ||
		char == '.' ||
		char == '~'
}
