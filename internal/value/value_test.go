package value

import (
	"math"
	"strings"
	"testing"
)

func TestNumberString(t *testing.T) {
	var first float64 = 0.1
	var second float64 = 0.2

	cases := []struct {
		input    float64
		expected string
	}{
		{2, "2"},
		{2.5, "2.5"},
		{first + second, "0.30000000000000004"},
		{1e21, "1e+21"},
		{1e-7, "1e-7"},
		{1e-6, "0.000001"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.NaN(), "NaN"},
		{math.Copysign(0, -1), "0"},
	}

	for _, test := range cases {
		if actual := NumberString(test.input); actual != test.expected {
			t.Fatalf("NumberString(%v) = %q, expected %q", test.input, actual, test.expected)
		}
	}
}

func TestParseNumber(t *testing.T) {
	valid := []struct {
		input    string
		expected float64
	}{
		{"17", 17},
		{" 1_000 ", 1000},
		{"1e3", 1000},
		{"+5", 5},
		{"-3.5", -3.5},
		{"9007199254740991", 9007199254740991},
		{"1e16", 1e16},
	}

	for _, test := range valid {
		actual, ok := ParseNumber(test.input)

		if !ok || actual != test.expected {
			t.Fatalf("ParseNumber(%q) = (%v, %v), expected (%v, true)", test.input, actual, ok, test.expected)
		}
	}

	invalid := []string{
		"", ".5", "1_", "1__0", "0x10", "Infinity", "1,5", "abc",
		"9007199254740993", "-9007199254740993",
	}

	for _, input := range invalid {
		if actual, ok := ParseNumber(input); ok {
			t.Fatalf("ParseNumber(%q) = (%v, true), expected rejection", input, actual)
		}
	}
}

func TestEqualNestedLists(t *testing.T) {
	left := &List{Elements: []Value{1.0, &List{Elements: []Value{2.0}}}}
	right := &List{Elements: []Value{1.0, &List{Elements: []Value{2.0}}}}

	if !Equal(left, right) {
		t.Fatal("equal nested lists were reported as different")
	}

	right.Elements[1].(*List).Elements[0] = 3.0

	if Equal(left, right) {
		t.Fatal("different nested lists were reported as equal")
	}
}

func TestEqualFlatListScalars(t *testing.T) {
	left := &List{Elements: []Value{1.0, "satu", true, Null, Nothing}}
	right := &List{Elements: []Value{1.0, "satu", true, Null, Nothing}}

	if !Equal(left, right) {
		t.Fatal("equal flat lists were reported as different")
	}

	right.Elements[4] = Null

	if Equal(left, right) {
		t.Fatal("a flat list containing nothing was reported equal to null")
	}
}

func TestEqualNestedNothing(t *testing.T) {
	left := &List{Elements: []Value{&List{Elements: []Value{Nothing}}}}
	right := &List{Elements: []Value{&List{Elements: []Value{Nothing}}}}

	if !Equal(left, right) {
		t.Fatal("nested nothing values were reported as different")
	}

	right.Elements[0].(*List).Elements[0] = Null

	if Equal(left, right) {
		t.Fatal("nested nothing was reported equal to null")
	}
}

func TestEqualNilListElements(t *testing.T) {
	var nilList *List

	left := &List{Elements: []Value{nilList, 1.0}}
	right := &List{Elements: []Value{nilList, 1.0}}

	if !Equal(left, right) {
		t.Fatal("equal lists with nil elements were reported as different")
	}

	right.Elements[0] = &List{}

	if Equal(left, right) {
		t.Fatal("a nil element was reported equal to an empty list")
	}

	if !Equal(nilList, nilList) {
		t.Fatal("a nil list was reported different from itself")
	}

	if Equal(nilList, &List{}) {
		t.Fatal("a nil list was reported equal to an empty list")
	}

	if display := Display(&List{Elements: []Value{nilList}}, false); display != "[[...]]" {
		t.Fatalf("unexpected nil-list display: %q", display)
	}
}

func TestEqualFlatAndNestedBoundary(t *testing.T) {
	flat := &List{Elements: []Value{1.0, 2.0}}
	nested := &List{Elements: []Value{1.0, &List{Elements: []Value{2.0}}}}

	if Equal(flat, nested) || Equal(nested, flat) {
		t.Fatal("a flat list and a nested list were reported equal")
	}
}

func TestCycleSafeDisplayAndEquality(t *testing.T) {
	list := &List{}
	list.Elements = []Value{list}

	display := Display(list, false)

	if !strings.Contains(display, "[...]") {
		t.Fatalf("cyclic display did not contain a cycle marker: %q", display)
	}

	if !Equal(list, list) {
		t.Fatal("a cyclic list should equal itself")
	}

	if _, ok := ListDepth(list); ok {
		t.Fatal("ListDepth should reject a cyclic list")
	}

	if !ContainsList(list, list) {
		t.Fatal("ContainsList should find the target")
	}
}

func TestDeepCopyPreservesDAG(t *testing.T) {
	shared := &List{Elements: []Value{1.0}}
	original := &List{Elements: []Value{shared, shared}}
	copied := DeepCopy(original).(*List)
	first := copied.Elements[0].(*List)
	second := copied.Elements[1].(*List)

	if first != second {
		t.Fatal("DeepCopy did not preserve shared references")
	}

	if first == shared {
		t.Fatal("DeepCopy returned the original child")
	}

	first.Elements[0] = 2.0

	if shared.Elements[0] != 1.0 {
		t.Fatal("mutating the copy changed the original")
	}
}

func TestDescribeRedactsStringsAndLists(t *testing.T) {
	secret := "hunter2-SECRET"
	description := Describe(secret)

	if strings.Contains(description, secret) {
		t.Fatalf("Describe leaked the string value: %q", description)
	}

	if description != "string (panjang 14)" {
		t.Fatalf("unexpected string description: %q", description)
	}

	listDescription := Describe(&List{Elements: []Value{1.0, 2.0}})

	if listDescription != "list (2 elemen)" {
		t.Fatalf("unexpected list description: %q", listDescription)
	}
}

func TestQuoteEscapesControlCharacters(t *testing.T) {
	quoted := Quote("\x1b\x00")

	if strings.ContainsRune(quoted, '\x1b') || strings.ContainsRune(quoted, '\x00') {
		t.Fatalf("Quote left raw control characters: %q", quoted)
	}

	if !strings.Contains(quoted, `\x1b`) || !strings.Contains(quoted, `\x00`) {
		t.Fatalf("Quote did not escape control characters: %q", quoted)
	}
}

func TestDeepListsCompareEqual(t *testing.T) {
	left := &List{}
	right := &List{}
	leftCursor := left
	rightCursor := right

	for index := 0; index < 1100; index++ {
		nextLeft := &List{}
		nextRight := &List{}
		leftCursor.Elements = []Value{nextLeft}
		rightCursor.Elements = []Value{nextRight}
		leftCursor = nextLeft
		rightCursor = nextRight
	}

	if !Equal(left, right) {
		t.Fatal("deep structurally equal lists were reported as different")
	}

	depth, ok := ListDepth(left)

	if !ok || depth <= MaxValueDepth {
		t.Fatalf("ListDepth returned (%d, %v), expected a depth above %d", depth, ok, MaxValueDepth)
	}
}

func TestDisplayLargeQuotedStringBudget(t *testing.T) {
	text := strings.Repeat("\x00", 300_000)
	list := &List{Elements: []Value{text}}
	output := Display(list, false)

	if len([]rune(output)) > MaxDisplayRunes+3 {
		t.Fatalf("display output exceeded budget: %d runes", len([]rune(output)))
	}

	if !strings.HasSuffix(output, "...") {
		t.Fatal("display output did not indicate truncation")
	}

	if !strings.HasPrefix(output, `["\x00`) {
		t.Fatalf("unexpected quoted prefix: %q", output[:min(20, len(output))])
	}
}

func TestDeepCopyStop(t *testing.T) {
	list := &List{Elements: make([]Value, 10000)}
	calls := 0

	_, stopped := DeepCopyWithStop(list, func() bool {
		calls++
		return calls >= 2
	})

	if !stopped {
		t.Fatal("DeepCopyWithStop did not stop")
	}
}

func TestDisplayStop(t *testing.T) {
	list := &List{Elements: make([]Value, 10000)}
	calls := 0

	_, stopped := DisplayWithStop(list, false, func() bool {
		calls++
		return calls >= 2
	})

	if !stopped {
		t.Fatal("DisplayWithStop did not stop")
	}
}

func TestDisplayAstralControlBudget(t *testing.T) {
	text := strings.Repeat(string(rune(0xE0001)), 200_000)
	list := &List{Elements: []Value{text}}
	output := Display(list, false)

	if len([]rune(output)) > MaxDisplayRunes+3 {
		t.Fatalf("astral control characters exceeded the display budget: %d runes", len([]rune(output)))
	}

	if !strings.HasSuffix(output, "...") {
		t.Fatal("display output did not indicate truncation")
	}
}

func TestDisplayBudget(t *testing.T) {
	list := &List{Elements: []Value{1.0}}

	for index := 0; index < 30; index++ {
		list = &List{Elements: []Value{list, list}}
	}

	output := Display(list, false)

	if len([]rune(output)) > MaxDisplayRunes+3 {
		t.Fatalf("display output exceeded budget: %d runes", len([]rune(output)))
	}

	if !strings.HasSuffix(output, "...") {
		t.Fatal("display output did not indicate truncation")
	}
}
