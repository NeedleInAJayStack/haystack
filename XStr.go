package haystack

import "encoding/json"

// XStr is an extended string which is a type name and value encoded as a string.
// It is used as a generic value when an XStr is decoded without any predefined type.
type XStr struct {
	valType string
	val     string
}

// NewXStr creates a new XStr object.
func NewXStr(valType string, val string) XStr {
	return XStr{valType: valType, val: val}
}

// Type returns the XStr object type
func (xStr XStr) Type() string {
	return xStr.valType
}

// Val returns the XStr object value
func (xStr XStr) Val() string {
	return xStr.val
}

// ToZinc representes the object as: <valType>("<val>")
func (xStr XStr) ToZinc() string {
	result := xStr.valType
	result = result + "(\""
	result = result + xStr.val
	result = result + "\")"

	return result
}

// MarshalJSON represents the object as: {"_kind":"xstr","type":<valType>,"val":<val>}
func (xStr XStr) MarshalJSON() ([]byte, error) {
	return marshalXStr(xStr.valType, xStr.val)
}

func marshalXStr(valType string, val string) ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"_kind"`
		Type string `json:"type"`
		Val  string `json:"val"`
	}{"xstr", valType, val})
}

// UnmarshalJSON decodes the Haystack JSON representation of a XStr.
func (xStr *XStr) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(XStr)
	if !ok {
		return typeError("XStr", val)
	}
	*xStr = typed
	return nil
}

// xStrFromJSON returns a Bin for the "Bin" type, and an XStr otherwise.
func xStrFromJSON(obj map[string]interface{}) (Val, error) {
	valType, err := stringField(obj, "type")
	if err != nil {
		return nil, err
	}
	val, err := stringField(obj, "val")
	if err != nil {
		return nil, err
	}
	if valType == "Bin" {
		return NewBin(val), nil
	}
	return NewXStr(valType, val), nil
}
