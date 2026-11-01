// Package builtins centralizes the names and arities of Basa's built-in
// functions so the checker and interpreter cannot drift apart.
package builtins

// Arity maps each built-in function to its required argument count.
var Arity = map[string]int{
	"tampilkan":  1,
	"print":      1,
	"tanya":      1,
	"tanyaAngka": 1,
	"panjang":    1,
	"angka":      1,
	"teks":       1,
	"salin":      1,
}

// IsBuiltin reports whether name is a built-in function.
func IsBuiltin(name string) bool {
	_, found := Arity[name]
	return found
}
