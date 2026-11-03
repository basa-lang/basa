package value

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxValueDepth   = 1000
	MaxDisplayRunes = 1_000_000
	MaxStringBytes  = 10 << 20
	// MaxSafeInteger is the largest integer that float64 can represent
	// exactly for every arithmetic result. Larger integer literals and
	// integer-shaped conversion inputs are rejected instead of rounded.
	MaxSafeInteger = 1<<53 - 1
)

// Value is any runtime value. Concrete types are float64, string, bool,
// NullType, *List, and (internally) NothingType.
type Value = any

// List is Basa's ordered collection type.
type List struct {
	Elements []Value
}

// NullType is the type of the null literal.
type NullType struct{}

var Null = NullType{}

// NothingType marks a procedure call that produced no value.
type NothingType struct{}

var Nothing = NothingType{}

func TypeName(v Value) string {
	switch v.(type) {
	case float64:
		return "number"
	case string:
		return "string"
	case bool:
		return "boolean"
	case NullType:
		return "null"
	case *List:
		return "list"
	case NothingType:
		return "nothing"
	default:
		return "unknown"
	}
}

type listPair struct {
	left  *List
	right *List
}

func Equal(a, b Value) bool {
	switch a.(type) {
	case float64, string, bool, NullType, NothingType:
		return equalScalar(a, b)
	}

	leftList, leftOK := a.(*List)
	rightList, rightOK := b.(*List)

	if !leftOK || !rightOK {
		return false
	}

	if leftList == nil || rightList == nil {
		return leftList == rightList
	}

	if leftList == rightList {
		return true
	}

	if len(leftList.Elements) != len(rightList.Elements) {
		return false
	}

	flat := true

	for index := range leftList.Elements {
		switch leftList.Elements[index].(type) {
		case float64, string, bool, NullType, NothingType:
			if !equalScalar(leftList.Elements[index], rightList.Elements[index]) {
				return false
			}
		default:
			flat = false
		}

		if !flat {
			break
		}
	}

	if flat {
		return true
	}

	type pair struct {
		left  Value
		right Value
	}

	stack := []pair{{left: a, right: b}}
	visited := make(map[listPair]bool)

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		switch left := current.left.(type) {
		case float64:
			right, ok := current.right.(float64)
			if !ok || left != right {
				return false
			}
		case string:
			right, ok := current.right.(string)
			if !ok || left != right {
				return false
			}
		case bool:
			right, ok := current.right.(bool)
			if !ok || left != right {
				return false
			}
		case NullType:
			if _, ok := current.right.(NullType); !ok {
				return false
			}
		case NothingType:
			if _, ok := current.right.(NothingType); !ok {
				return false
			}
		case *List:
			right, ok := current.right.(*List)
			if !ok {
				return false
			}

			if left == nil || right == nil {
				if left != right {
					return false
				}

				continue
			}

			if left == right {
				continue
			}

			key := listPair{left: left, right: right}
			if visited[key] {
				continue
			}
			visited[key] = true

			if len(left.Elements) != len(right.Elements) {
				return false
			}

			for index := range left.Elements {
				stack = append(stack, pair{
					left:  left.Elements[index],
					right: right.Elements[index],
				})
			}
		default:
			return false
		}
	}

	return true
}

func equalScalar(a, b Value) bool {
	switch left := a.(type) {
	case float64:
		right, ok := b.(float64)
		return ok && left == right
	case string:
		right, ok := b.(string)
		return ok && left == right
	case bool:
		right, ok := b.(bool)
		return ok && left == right
	case NullType:
		_, ok := b.(NullType)
		return ok
	case NothingType:
		_, ok := b.(NothingType)
		return ok
	default:
		return false
	}
}

func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')

	for _, r := range s {
		writeEscapedRune(&b, r)
	}

	b.WriteByte('"')
	return b.String()
}

func writeEscapedRune(builder *strings.Builder, r rune) {
	switch r {
	case '\\':
		builder.WriteString(`\\`)
	case '"':
		builder.WriteString(`\"`)
	case '\n':
		builder.WriteString(`\n`)
	case '\t':
		builder.WriteString(`\t`)
	case '\r':
		builder.WriteString(`\r`)
	default:
		if isControlRune(r) {
			builder.WriteString(escapeRune(r))
		} else {
			builder.WriteRune(r)
		}
	}
}

func escapedRuneWidth(r rune) int {
	switch r {
	case '\\', '"', '\n', '\t', '\r':
		return 2
	}

	if isControlRune(r) {
		return len(escapeRune(r))
	}

	return 1
}

func escapeStringRune(r rune) string {
	var builder strings.Builder
	writeEscapedRune(&builder, r)
	return builder.String()
}

// Display renders a value for tampilkan, teks, interpolation, and the REPL.
// MaxDisplayRunes bounds list expansion only. A top-level string is returned
// intact because cutting a valid string would silently corrupt data; the
// interpreter keeps strings within MaxStringBytes.
func Display(v Value, inList bool) string {
	text, _ := DisplayWithStop(v, inList, nil)
	return text
}

// DisplayWithStop is Display with a cooperative stop callback checked while a
// large list or string is expanded. The second result reports whether the stop
// callback interrupted rendering.
func DisplayWithStop(v Value, inList bool, stop func() bool) (string, bool) {
	if text, ok := v.(string); ok && !inList {
		return text, false
	}

	switch value := v.(type) {
	case float64:
		return NumberString(value), false
	case bool:
		if value {
			return "benar", false
		}

		return "salah", false
	case NullType:
		return "null", false
	case NothingType:
		return "nothing", false
	}

	const displayProbeLimit = 4096

	state := &displayState{remaining: MaxDisplayRunes, stop: stop}
	var builder strings.Builder
	var visited map[*List]bool

	if list, ok := v.(*List); ok && list != nil {
		probe := len(list.Elements)
		if probe > displayProbeLimit {
			probe = displayProbeLimit
		}

		nested := false

		for index := 0; index < probe; index++ {
			if index%1024 == 1023 && state.halt() {
				break
			}

			if _, ok := list.Elements[index].(*List); ok {
				nested = true
				break
			}
		}

		// A long flat list may still contain a nested list after the probe.
		// Allocate the cycle map conservatively so the scan stays bounded.
		if nested || len(list.Elements) > probe {
			visited = make(map[*List]bool)
		}

		if len(list.Elements) > 0 {
			size := len(list.Elements)*4 + 2
			if size > 4096 {
				size = 4096
			}

			builder.Grow(size)
		}
	}

	displayTo(&builder, v, inList, 0, visited, state)

	if state.truncated && !state.stopped && !strings.HasSuffix(builder.String(), "...") {
		builder.WriteString("...")
	}

	return builder.String(), state.stopped
}

type displayState struct {
	remaining int
	truncated bool
	stopped   bool
	stop      func() bool
	checks    int
}

func (s *displayState) halt() bool {
	if s.stopped {
		return true
	}

	if s.stop == nil {
		return false
	}

	s.checks++

	if s.checks < 1024 {
		return false
	}

	s.checks = 0

	if s.stop() {
		s.stopped = true
	}

	return s.stopped
}

func displayTo(
	builder *strings.Builder,
	v Value,
	inList bool,
	depth int,
	visited map[*List]bool,
	state *displayState,
) {
	if state.halt() {
		return
	}

	if state.remaining <= 0 {
		state.truncated = true
		return
	}

	switch x := v.(type) {
	case float64:
		writeDisplayText(builder, NumberString(x), state)
	case string:
		if inList {
			writeQuotedDisplayString(builder, x, state)
		} else {
			writeDisplayText(builder, x, state)
		}
	case bool:
		if x {
			writeDisplayText(builder, "benar", state)
		} else {
			writeDisplayText(builder, "salah", state)
		}
	case NullType:
		writeDisplayText(builder, "null", state)
	case *List:
		if x == nil {
			writeDisplayText(builder, "[...]", state)
			return
		}

		if depth >= MaxValueDepth || (visited != nil && visited[x]) {
			writeDisplayText(builder, "[...]", state)
			return
		}

		if visited != nil {
			visited[x] = true
			defer delete(visited, x)
		}

		writeDisplayText(builder, "[", state)

		for index, element := range x.Elements {
			if state.halt() {
				return
			}

			if state.remaining <= 0 {
				state.truncated = true
				return
			}

			if index > 0 {
				writeDisplayText(builder, ", ", state)
			}

			displayTo(builder, element, true, depth+1, visited, state)
		}

		writeDisplayText(builder, "]", state)
	case NothingType:
		writeDisplayText(builder, "nothing", state)
	default:
		writeDisplayText(builder, fmt.Sprintf("%v", v), state)
	}
}

func writeDisplayText(builder *strings.Builder, text string, state *displayState) {
	if state.remaining <= 0 {
		state.truncated = true
		return
	}

	count := utf8.RuneCountInString(text)

	if count <= state.remaining {
		builder.WriteString(text)
		state.remaining -= count
		return
	}

	written := 0

	for _, r := range text {
		if written >= state.remaining {
			break
		}

		builder.WriteRune(r)
		written++
	}

	state.remaining = 0
	state.truncated = true
}

// writeQuotedDisplayString renders a string inside a list while respecting the
// remaining display budget. It never builds a full quoted copy or a []rune of
// the source string, so a 10 MB string cannot amplify memory use when only a
// prefix is visible.
func writeQuotedDisplayString(builder *strings.Builder, text string, state *displayState) {
	if state.remaining <= 0 {
		state.truncated = true
		return
	}

	builder.WriteByte('"')
	state.remaining--

	for _, r := range text {
		if state.halt() {
			return
		}

		width := escapedRuneWidth(r)

		if width > state.remaining {
			if state.remaining > 0 {
				escaped := []rune(escapeStringRune(r))
				builder.WriteString(string(escaped[:state.remaining]))
				state.remaining = 0
			}

			state.truncated = true
			return
		}

		writeEscapedRune(builder, r)
		state.remaining -= width
	}

	if state.remaining > 0 {
		builder.WriteByte('"')
		state.remaining--
		return
	}

	state.truncated = true
}

// Describe returns a diagnostic representation for error messages. Strings and
// lists are summarized instead of expanded so that values read through tanya
// cannot leak into logs or terminal scrollback.
func Describe(v Value) string {
	switch x := v.(type) {
	case float64:
		return "number " + NumberString(x)
	case string:
		return fmt.Sprintf("string (panjang %d)", utf8.RuneCountInString(x))
	case bool:
		if x {
			return "boolean benar"
		}
		return "boolean salah"
	case NullType:
		return "null"
	case *List:
		return fmt.Sprintf("list (%d elemen)", len(x.Elements))
	case NothingType:
		return "nothing"
	default:
		return TypeName(v)
	}
}

type copyState struct {
	stop    func() bool
	checks  int
	stopped bool
}

func (s *copyState) halt() bool {
	if s.stopped {
		return true
	}

	if s.stop == nil {
		return false
	}

	s.checks++

	if s.checks < 1024 {
		return false
	}

	s.checks = 0

	if s.stop() {
		s.stopped = true
	}

	return s.stopped
}

func DeepCopy(v Value) Value {
	copied, _ := DeepCopyWithStop(v, nil)
	return copied
}

// DeepCopyWithStop copies a value while checking stop every 1024 nodes. The
// second result reports whether the copy was interrupted.
func DeepCopyWithStop(v Value, stop func() bool) (Value, bool) {
	state := &copyState{stop: stop}
	copied := deepCopy(v, 0, make(map[*List]*List), state)
	return copied, state.stopped
}

func deepCopy(v Value, depth int, memo map[*List]*List, state *copyState) Value {
	if state.halt() {
		return v
	}

	list, ok := v.(*List)

	if !ok {
		return v
	}

	if existing, found := memo[list]; found {
		return existing
	}

	copy := &List{Elements: make([]Value, len(list.Elements))}
	memo[list] = copy

	if depth > MaxValueDepth {
		copy.Elements = append([]Value(nil), list.Elements...)
		return copy
	}

	for i, element := range list.Elements {
		if state.stopped {
			break
		}

		copy.Elements[i] = deepCopy(element, depth+1, memo, state)
	}

	return copy
}

// ListDepth returns the nesting depth of a list value. The second return is
// false when the structure contains a cycle.
func ListDepth(v Value) (int, bool) {
	root, ok := v.(*List)

	if !ok {
		return 0, true
	}

	type frame struct {
		list     *List
		next     int
		depth    int
		maxChild int
	}

	active := map[*List]bool{root: true}
	memo := make(map[*List]int)
	stack := []frame{{list: root, depth: 1}}

	for len(stack) > 0 {
		current := &stack[len(stack)-1]

		if current.depth > MaxValueDepth {
			return current.depth, true
		}

		if current.next >= len(current.list.Elements) {
			nodeDepth := 1 + current.maxChild
			memo[current.list] = nodeDepth

			if nodeDepth > MaxValueDepth {
				return nodeDepth, true
			}

			delete(active, current.list)
			stack = stack[:len(stack)-1]

			if len(stack) > 0 {
				parent := &stack[len(stack)-1]
				if nodeDepth > parent.maxChild {
					parent.maxChild = nodeDepth
				}
			}

			continue
		}

		element := current.list.Elements[current.next]
		current.next++

		child, ok := element.(*List)
		if !ok {
			continue
		}

		if active[child] {
			return 0, false
		}

		if depth, found := memo[child]; found {
			if depth > current.maxChild {
				current.maxChild = depth
			}
			continue
		}

		if current.depth+1 > MaxValueDepth {
			return current.depth + 1, true
		}

		active[child] = true
		stack = append(stack, frame{list: child, depth: current.depth + 1})
	}

	return memo[root], true
}

// ContainsList reports whether target appears anywhere inside root.
func ContainsList(root, target *List) bool {
	if root == nil || target == nil {
		return false
	}

	visited := make(map[*List]bool)
	stack := []*List{root}

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if current == target {
			return true
		}

		if visited[current] {
			continue
		}

		visited[current] = true

		for _, element := range current.Elements {
			if child, ok := element.(*List); ok {
				stack = append(stack, child)
			}
		}
	}

	return false
}

func MatchesType(v Value, typeName string) bool {
	switch typeName {
	case "number":
		_, ok := v.(float64)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "list":
		_, ok := v.(*List)
		return ok
	default:
		return false
	}
}

var numberPattern = regexp.MustCompile(
	`^[+-]?[0-9]+(_[0-9]+)*(\.[0-9]+(_[0-9]+)*)?([eE][+-]?[0-9]+(_[0-9]+)*)?$`,
)

// ParseNumber converts user input into a number using the same forms as a
// numeric literal. It rejects empty input, locale-style commas, and
// non-finite values.
func ParseNumber(input string) (float64, bool) {
	trimmed := strings.TrimSpace(input)

	if !numberPattern.MatchString(trimmed) {
		return 0, false
	}

	clean := strings.ReplaceAll(trimmed, "_", "")
	number, err := strconv.ParseFloat(clean, 64)

	if err != nil || math.IsInf(number, 0) || math.IsNaN(number) {
		return 0, false
	}

	if !strings.ContainsAny(trimmed, ".eE") && math.Abs(number) > MaxSafeInteger {
		return 0, false
	}

	return number, true
}

// NumberString renders a number using the shortest representation that round
// trips, with decimal notation for magnitudes between 1e-6 and 1e21, matching
// JavaScript's display range.
func NumberString(number float64) string {
	if number == 0 {
		return "0"
	}

	if math.IsInf(number, 1) {
		return "Infinity"
	}

	if math.IsInf(number, -1) {
		return "-Infinity"
	}

	if math.IsNaN(number) {
		return "NaN"
	}

	absolute := math.Abs(number)

	if absolute >= 1e21 || absolute < 1e-6 {
		return normalizeExponent(strconv.FormatFloat(number, 'e', -1, 64))
	}

	return strconv.FormatFloat(number, 'f', -1, 64)
}

func normalizeExponent(text string) string {
	index := strings.IndexAny(text, "eE")

	if index < 0 {
		return text
	}

	mantissa := text[:index]
	exponent := text[index+1:]
	sign := ""

	if len(exponent) > 0 && (exponent[0] == '+' || exponent[0] == '-') {
		sign = string(exponent[0])
		exponent = exponent[1:]
	}

	exponent = strings.TrimLeft(exponent, "0")

	if exponent == "" {
		exponent = "0"
	}

	return mantissa + "e" + sign + exponent
}

func isControlRune(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) ||
		unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r)
}

func escapeRune(r rune) string {
	if r <= 0xff {
		return fmt.Sprintf("\\x%02x", r)
	}

	return fmt.Sprintf("\\u%04x", r)
}
