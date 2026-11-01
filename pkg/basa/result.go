package basa

// Result holds the value of the last top-level statement when that statement
// is an expression. Value is the zero Value for any other statement.
type Result struct {
	Value Value
}
