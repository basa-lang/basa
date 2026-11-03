package basa

import (
	"math"
	"unicode/utf8"

	"github.com/basa-lang/basa/internal/value"
)

// Value is an opaque Basa value. The zero value is the absence of a value.
//
// A Value is a view of engine state. It is not a deep copy and is not safe for
// concurrent use with the engine that owns it.
type Value struct {
	inner value.Value
}

// IsNothing reports whether the value is absent, as for a statement that
// produces no value.
func (v Value) IsNothing() bool {
	return v.inner == nil
}

// IsNull reports whether the value is the Basa null value.
func (v Value) IsNull() bool {
	_, ok := v.inner.(value.NullType)
	return ok
}

// Type returns the Basa type name. It returns "nothing" when no value exists.
func (v Value) Type() string {
	if v.inner == nil {
		return "nothing"
	}

	return value.TypeName(v.inner)
}

// Display returns the value in the same form that tampilkan uses. A string
// value can contain raw program text. Escape it before terminal or log use.
func (v Value) Display() string {
	if v.inner == nil {
		return ""
	}

	return value.Display(v.inner, false)
}

// String returns the display form. It implements fmt.Stringer.
func (v Value) String() string {
	return v.Display()
}

// AsNumber returns the number and true when the value is a number.
func (v Value) AsNumber() (float64, bool) {
	number, ok := v.inner.(float64)
	return number, ok
}

// AsString returns the string and true when the value is a string. The string
// can contain raw program text. Escape it before terminal or log use.
func (v Value) AsString() (string, bool) {
	text, ok := v.inner.(string)
	return text, ok
}

// AsBool returns the boolean and true when the value is a boolean.
func (v Value) AsBool() (bool, bool) {
	boolean, ok := v.inner.(bool)
	return boolean, ok
}

// AsList returns a new slice of top-level elements and true when the value is
// a list. The slice is a snapshot of the list structure, not a deep copy.
func (v Value) AsList() ([]Value, bool) {
	list, ok := v.inner.(*value.List)
	if !ok || list == nil {
		return nil, false
	}

	elements := make([]Value, len(list.Elements))

	for index, element := range list.Elements {
		elements[index] = wrapValue(element)
	}

	return elements, true
}

// Index returns a top-level list element and true when the value is a list
// and index is in range. The element is a view of the list, not a deep copy.
func (v Value) Index(index int) (Value, bool) {
	list, ok := v.inner.(*value.List)
	if !ok || list == nil || index < 0 || index >= len(list.Elements) {
		return Value{}, false
	}

	return wrapValue(list.Elements[index]), true
}

// ListLength returns the number of top-level elements and true when the value
// is a list.
func (v Value) ListLength() (int, bool) {
	list, ok := v.inner.(*value.List)
	if !ok || list == nil {
		return 0, false
	}

	return len(list.Elements), true
}

// Equal reports whether two values are equal under Basa equality rules. Two
// absent values are equal.
func (v Value) Equal(other Value) bool {
	if v.inner == nil || other.inner == nil {
		return v.inner == nil && other.inner == nil
	}

	return value.Equal(v.inner, other.inner)
}

// NewNumber creates a finite number value for a host function result.
func NewNumber(number float64) (Value, error) {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return Value{}, newUsageError(
			"Angka host harus terbatas.",
			"Gunakan nilai yang terbatas, bukan NaN atau Infinity.")
	}

	return Value{inner: number}, nil
}

// NewString creates a valid UTF-8 string within the language string limit for
// a host function result.
func NewString(text string) (Value, error) {
	if !utf8.ValidString(text) || len(text) > value.MaxStringBytes {
		return Value{}, newUsageError(
			"String host tidak sah.",
			"Gunakan UTF-8 yang valid dengan panjang paling banyak 10 MiB.")
	}

	return Value{inner: text}, nil
}

// NewBool creates a boolean value for a host function result.
func NewBool(boolean bool) Value {
	return Value{inner: boolean}
}

// NewNull creates the Basa null value for a host function result.
func NewNull() Value {
	return Value{inner: value.Null}
}

// NewList creates a list value for a host function result. It copies the
// element slice. An absent element (the zero Value) is invalid.
func NewList(elements []Value) (Value, error) {
	list := &value.List{Elements: make([]value.Value, len(elements))}

	for index, element := range elements {
		if element.inner == nil {
			return Value{}, newUsageError(
				"Elemen list tidak boleh kosong.",
				"Gunakan NewNull untuk elemen null.")
		}

		list.Elements[index] = element.inner
	}

	return Value{inner: list}, nil
}

func wrapValue(inner value.Value) Value {
	if inner == nil {
		return Value{}
	}

	if _, ok := inner.(value.NothingType); ok {
		return Value{}
	}

	return Value{inner: inner}
}
