package interpreter

import (
	"strings"
	"testing"
)

type noopIO struct{}

func (noopIO) Write(string) {}

func (noopIO) ReadLine() (string, bool) {
	return "", false
}

func TestRuneCacheKeepsMediumStrings(t *testing.T) {
	penafsir := New(noopIO{}, "")
	first := strings.Repeat("a", 600_000)
	second := strings.Repeat("b", 600_000)

	firstRunes := penafsir.runesFor(first)
	secondRunes := penafsir.runesFor(second)
	firstAgain := penafsir.runesFor(first)

	if len(firstRunes) != 600_000 || len(secondRunes) != 600_000 {
		t.Fatal("unexpected rune counts")
	}

	if &firstRunes[0] != &firstAgain[0] {
		t.Fatal("alternating medium strings evicted each other from the rune cache")
	}
}
