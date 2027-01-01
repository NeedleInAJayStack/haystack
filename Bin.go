package haystack

// Bin models a binary file with a MIME type.
type Bin struct {
	mime string
}

// NewBin creates a new Bin object.
func NewBin(mime string) Bin {
	return Bin{mime: mime}
}

// ToZinc representes the object as: "{@code Bin("<mime>")}"
func (bin Bin) ToZinc() string {
	return "Bin(\"" + bin.mime + "\")"
}

// MarshalJSON represents the object as: {"_kind":"xstr","type":"Bin","val":<mime>}
func (bin Bin) MarshalJSON() ([]byte, error) {
	return marshalXStr("Bin", bin.mime)
}

// UnmarshalJSON decodes the Haystack JSON representation of a Bin.
func (bin *Bin) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Bin)
	if !ok {
		return typeError("Bin", val)
	}
	*bin = typed
	return nil
}
