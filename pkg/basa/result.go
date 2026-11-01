package basa

// Result holds the value of the last top-level expression. Value is the zero
// Value when the last statement produces no value.
type Result struct {
	Value Value
}
