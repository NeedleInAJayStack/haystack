package haystack

import (
	"bufio"
	"encoding/json"
	"strings"
)

// List is a list of Val items.
type List struct {
	vals []Val
}

// NewList creates a new List object.
func NewList(vals []Val) List {
	return List{vals: vals}
}

// Get returns the val at the given index
func (list List) Get(index int) Val {
	return list.vals[index]
}

// Size returns the number of vals in the list
func (list List) Size() int {
	return len(list.vals)
}

// MarshalJSON represents the object as: "[<val1>, <val2>, ...]"
func (list List) MarshalJSON() ([]byte, error) {
	if list.vals == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(list.vals)
}

// UnmarshalJSON decodes the Haystack JSON representation of a List.
func (list *List) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(List)
	if !ok {
		return typeError("List", val)
	}
	*list = typed
	return nil
}

func listFromJSON(jsonList []interface{}) (List, error) {
	items := []Val{}
	for _, jsonVal := range jsonList {
		val, err := valFromJSON(jsonVal)
		if err != nil {
			return List{}, err
		}
		items = append(items, val)
	}

	return NewList(items), nil
}

// ToZinc representes the object as: "[<val1>, <val2>, ...]"
func (list List) ToZinc() string {
	builder := new(strings.Builder)
	out := bufio.NewWriter(builder)
	list.WriteZincTo(out)
	out.Flush()
	return builder.String()
}

// WriteZincTo appends the Writer with the List zinc representation.
func (list List) WriteZincTo(buf *bufio.Writer) {
	buf.WriteString("[")
	for idx, val := range list.vals {
		if idx != 0 {
			buf.WriteString(", ")
		}
		buf.WriteString(val.ToZinc())
	}
	buf.WriteString("]")
}
