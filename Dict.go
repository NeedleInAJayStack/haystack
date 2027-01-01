package haystack

import (
	"bufio"
	"encoding/json"
	"sort"
	"strings"
)

// Dict is a map of name/Val pairs.
type Dict struct {
	items map[string]Val
}

// NewDict creates a new Dict object.
func NewDict(items map[string]Val) Dict {
	return Dict{items: items}
}

// EmptyDict creates a new Dict object.
func EmptyDict() Dict {
	return NewDict(map[string]Val{})
}

// Get returns the Val of the given name. If the name is not found, Null is returned.
func (dict Dict) Get(name string) Val {
	val := dict.items[name]
	if val == nil {
		val = NewNull()
	}
	return val
}

// Names returns the key names for the given dict.
func (dict Dict) Names() []string {
	names := []string{}
	for name := range dict.items {
		names = append(names, name)
	}
	return names
}

// Set sets the Val for the given name and returns a new Dict.
func (dict Dict) Set(name string, val Val) Dict {
	return dict.SetAll(map[string]Val{name: val})
}

// SetAll sets all the values in the input map and returns a new Dict.
func (dict Dict) SetAll(set map[string]Val) Dict {
	newDict := dict.dup()
	for name, val := range set {
		newDict.items[name] = val
	}
	return newDict
}

// dup duplicates the given Dict
func (dict Dict) dup() Dict {
	newItems := map[string]Val{}
	for name, val := range dict.items {
		newItems[name] = val
	}
	return Dict{items: newItems}
}

// Size returns the number of name/Val pairs.
func (dict Dict) Size() int {
	return len(dict.items)
}

// IsEmpty returns true if there is nothing in the Dict.
func (dict Dict) IsEmpty() bool {
	return len(dict.items) == 0
}

// MarshalJSON represents the object as: "{"<name1>":<val1>, "<name2>":<val2> ...}" with the names in alphabetical order.
func (dict Dict) MarshalJSON() ([]byte, error) {
	if dict.items == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(dict.items)
}

// UnmarshalJSON decodes the Haystack JSON representation of a Dict.
func (dict *Dict) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Dict)
	if !ok {
		return typeError("Dict", val)
	}
	*dict = typed
	return nil
}

// dictFromJSON ignores keys that are not valid tag names, including "_kind".
func dictFromJSON(jsonMap map[string]interface{}) (Dict, error) {
	items := map[string]Val{}
	for name, jsonVal := range jsonMap {
		if !isTagName(name) {
			continue
		}
		val, err := valFromJSON(jsonVal)
		if err != nil {
			return EmptyDict(), err
		}
		items[name] = val
	}

	return NewDict(items), nil
}

func isTagName(name string) bool {
	if name == "" || name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for _, char := range name {
		if !('a' <= char && char <= 'z' || 'A' <= char && char <= 'Z' || '0' <= char && char <= '9' || char == '_') {
			return false
		}
	}
	return true
}

// ToZinc representes the object as: "{<name1>:<val1> <name2>:<val2> ...}" with the names in alphabetical order.
// Markers don't require a val.
func (dict Dict) ToZinc() string {
	builder := new(strings.Builder)
	out := bufio.NewWriter(builder)
	dict.WriteZincTo(out, true)
	out.Flush()
	return builder.String()
}

// WriteZincTo appends the Writer with the Dict zinc representation.
func (dict Dict) WriteZincTo(buf *bufio.Writer, brackets bool) {
	if brackets {
		buf.WriteString("{")
	}

	names := dict.Names()
	sort.Strings(names)
	for idx, name := range names {
		if idx != 0 {
			buf.WriteString(" ")
		}
		buf.WriteString(name)

		val := dict.items[name]
		switch val := val.(type) {
		case Grid:
			val.WriteZincTo(buf, 1)
		case Marker:
			break
		default:
			buf.WriteString(":" + val.ToZinc())
		}
	}

	if brackets {
		buf.WriteString("}")
	}
}
