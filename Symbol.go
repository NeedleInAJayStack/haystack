package haystack

import (
	"bufio"
	"strings"
)

// Symbol is a name to a def in the meta-model namespace.
type Symbol struct {
	val string
}

// NewSymbol creates a new Symbol object
func NewSymbol(val string) Symbol {
	return Symbol{val: val}
}

// String returns the object's value directly as a Go string
func (symbol Symbol) String() string {
	return symbol.val
}

// MarshalJSON represents the object as: {"_kind":"symbol","val":<val>}
func (symbol Symbol) MarshalJSON() ([]byte, error) {
	return marshalKindVal("symbol", symbol.val)
}

// UnmarshalJSON decodes the Haystack JSON representation of a Symbol.
func (symbol *Symbol) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Symbol)
	if !ok {
		return typeError("Symbol", val)
	}
	*symbol = typed
	return nil
}

func symbolFromJSON(obj map[string]interface{}) (Symbol, error) {
	val, err := stringField(obj, "val")
	return NewSymbol(val), err
}

// ToZinc represents the symbol with a prefix `^`
func (symbol Symbol) ToZinc() string {
	builder := new(strings.Builder)
	out := bufio.NewWriter(builder)
	symbol.WriteZincTo(out)
	out.Flush()
	return builder.String()
}

// WriteZincTo writes the symbol with a prefix `^`
func (symbol Symbol) WriteZincTo(buf *bufio.Writer) {
	buf.WriteRune('^')
	buf.WriteString(symbol.val)
}
