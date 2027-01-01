package haystack

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Val represents a haystack tag value.
//
// Vals are encoded to JSON using the v4 format.
// See https://project-haystack.org/doc/docHaystack/Json
type Val interface {
	ToZinc() string
	json.Marshaler
}

// valFromJSON converts a standard unmarshalled JSON object into the correct Haystack Val object
func valFromJSON(jsonObj interface{}) (Val, error) {
	switch typedObj := jsonObj.(type) {
	case nil:
		return NewNull(), nil
	case bool:
		return NewBool(typedObj), nil
	case float64:
		return NewNumber(typedObj, ""), nil
	case string:
		return NewStr(typedObj), nil
	case []interface{}:
		return listFromJSON(typedObj)
	case map[string]interface{}:
		return valFromJSONObject(typedObj)
	default:
		return nil, fmt.Errorf("JSON type doesn't correlate to any haystack type: %T", typedObj)
	}
}

func valFromJSONObject(obj map[string]interface{}) (Val, error) {
	kind, err := optionalStringField(obj, "_kind")
	if err != nil {
		return nil, err
	}
	switch kind {
	case "", "dict":
		return dictFromJSON(obj)
	case "grid":
		return gridFromJSON(obj)
	case "marker":
		return NewMarker(), nil
	case "remove":
		return NewRemove(), nil
	case "na":
		return NewNA(), nil
	case "number":
		return numberFromJSON(obj)
	case "ref":
		return refFromJSON(obj)
	case "date":
		return dateFromJSON(obj)
	case "time":
		return timeFromJSON(obj)
	case "dateTime":
		return dateTimeFromJSON(obj)
	case "uri":
		return uriFromJSON(obj)
	case "coord":
		return coordFromJSON(obj)
	case "xstr":
		return xStrFromJSON(obj)
	case "symbol":
		return symbolFromJSON(obj)
	default:
		return nil, errors.New("unknown _kind: " + kind)
	}
}

// unmarshalVal returns a nil Val for "null", so that unmarshalling it is a no-op, as in encoding/json.
func unmarshalVal(buf []byte) (Val, error) {
	var jsonObj interface{}
	if err := json.Unmarshal(buf, &jsonObj); err != nil || jsonObj == nil {
		return nil, err
	}
	return valFromJSON(jsonObj)
}

func typeError(expected string, actual Val) error {
	return fmt.Errorf("cannot unmarshal %T into %s", actual, expected)
}

func marshalKindVal(kind string, val string) ([]byte, error) {
	return json.Marshal(struct {
		Kind string `json:"_kind"`
		Val  string `json:"val"`
	}{kind, val})
}

func stringField(obj map[string]interface{}, name string) (string, error) {
	val, ok := obj[name].(string)
	if !ok {
		return "", fmt.Errorf("'%s' must be a string", name)
	}
	return val, nil
}

func optionalStringField(obj map[string]interface{}, name string) (string, error) {
	if obj[name] == nil {
		return "", nil
	}
	return stringField(obj, name)
}
