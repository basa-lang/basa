package basa

import (
	"errors"
	"testing"
)

func TestEngineCheckCache(t *testing.T) {
	program, err := Compile("fungsi f() { kembalikan 1 }\nf()", "cache.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	engine, err := NewEngine(Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("first run: %v", err)
	}

	version := engine.interpreter.StateVersion()

	if !engine.hasCachedCheck || engine.cachedProgramID != program.id {
		t.Fatal("first run did not cache the check")
	}

	if engine.cachedStateVersion != version {
		t.Fatalf("cached version = %d, want %d", engine.cachedStateVersion, version)
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("second run: %v", err)
	}

	if engine.cachedStateVersion != version {
		t.Fatalf("cache version changed to %d, want %d", engine.cachedStateVersion, version)
	}

	if _, err := engine.RunSource("simpan x = 1", "state.basa"); err != nil {
		t.Fatalf("state run: %v", err)
	}

	if engine.cachedStateVersion == engine.interpreter.StateVersion() {
		t.Fatal("cache version must be stale after a new global")
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("run after state change: %v", err)
	}

	if engine.cachedStateVersion != engine.interpreter.StateVersion() {
		t.Fatalf("cache version = %d, want %d", engine.cachedStateVersion, engine.interpreter.StateVersion())
	}
}

func TestFunctionRegistrationDedup(t *testing.T) {
	program, err := Compile("fungsi f() { kembalikan 1 }\nf()", "dedup.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	engine, err := NewEngine(Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("first run: %v", err)
	}

	version := engine.interpreter.FunctionsVersion()

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("second run: %v", err)
	}

	if engine.interpreter.FunctionsVersion() != version {
		t.Fatalf("function version = %d, want %d", engine.interpreter.FunctionsVersion(), version)
	}
}

func TestFunctionSnapshotUpdatesBodyOnlyReplacement(t *testing.T) {
	engine, err := NewEngine(Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.RunSource("fungsi f(a: number) { kembalikan a }", "first.basa"); err != nil {
		t.Fatalf("first run: %v", err)
	}

	first := engine.interpreter.Functions()["f"]
	if len(first) != 1 || first[0].Pos.Line != 1 {
		t.Fatalf("unexpected first snapshot: %+v", first)
	}

	if _, err := engine.RunSource("\n\nfungsi f(a: number) { kembalikan a + 1 }", "second.basa"); err != nil {
		t.Fatalf("second run: %v", err)
	}

	version := engine.interpreter.FunctionsVersion()
	second := engine.interpreter.Functions()["f"]

	if len(second) != 1 || second[0].Pos.Line != 3 {
		t.Fatalf("body-only replacement left a stale snapshot: %+v", second)
	}

	if engine.interpreter.FunctionsVersion() != version {
		t.Fatalf("body-only replacement changed the function version: %d", version)
	}
}

func TestRunSourceChecksStateBeforeParsing(t *testing.T) {
	engine, err := NewEngine(Config{StateLimit: 1})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.RunSource("simpan x = 1", "state.basa"); err != nil {
		t.Fatalf("state run: %v", err)
	}

	_, err = engine.RunSource("tidak valid {{{", "bad.basa")
	if err == nil {
		t.Fatal("expected a state-limit error")
	}

	var publicError *Error
	if !errors.As(err, &publicError) || publicError.Kind != KindUsage {
		t.Fatalf("error = %v, want a usage error", err)
	}
}

func TestEngineRunSourceDoesNotRetainCompiledCache(t *testing.T) {
	program, err := Compile("1 + 2", "cache.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	engine, err := NewEngine(Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}

	if !engine.hasCachedCheck {
		t.Fatal("expected a cached check")
	}

	if _, err := engine.RunSource("1 + 3", "source.basa"); err != nil {
		t.Fatalf("run source: %v", err)
	}

	if engine.hasCachedCheck || engine.cachedProgramID != 0 {
		t.Fatal("RunSource must not retain a parsed program in the check cache")
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("warm cache: %v", err)
	}

	if _, err := engine.RunSource("tidak valid {{{", "bad.basa"); err == nil {
		t.Fatal("expected a syntax error")
	}

	if engine.hasCachedCheck || engine.cachedProgramID != 0 {
		t.Fatal("a failed RunSource must also clear the compiled-program cache")
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("warm cache for check failure: %v", err)
	}

	if _, err := engine.RunSource(`simpan x: number = "s"`, "semantic.basa"); err == nil {
		t.Fatal("expected a semantic error")
	}

	if engine.hasCachedCheck || engine.cachedProgramID != 0 {
		t.Fatal("a semantic failure must also clear the compiled-program cache")
	}
}

func TestEngineCheckCacheFunctionSignature(t *testing.T) {
	program, err := Compile("fungsi f(a: number) { }", "cache.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	engine, err := NewEngine(Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.Run(program); err != nil {
		t.Fatalf("first run: %v", err)
	}

	cachedVersion := engine.cachedStateVersion

	if _, err := engine.RunSource("fungsi f(a: string) { }", "replace.basa"); err != nil {
		t.Fatalf("replace: %v", err)
	}

	if engine.hasCachedCheck {
		t.Fatal("a source run must not leave a compiled-program cache entry")
	}

	if engine.cachedStateVersion != cachedVersion {
		t.Fatalf("source run changed the cached version from %d to %d", cachedVersion, engine.cachedStateVersion)
	}

	if cachedVersion == engine.interpreter.StateVersion() {
		t.Fatal("a function signature replacement must change the state version")
	}
}

func TestEngineRunChecksStateLimit(t *testing.T) {
	engine, err := NewEngine(Config{StateLimit: 1})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if _, err := engine.RunSource("simpan x = 1", "state.basa"); err != nil {
		t.Fatalf("state run: %v", err)
	}

	program, err := Compile("1 + 2", "program.basa")
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	_, err = engine.Run(program)
	if err == nil {
		t.Fatal("expected a state-limit error")
	}

	var publicError *Error
	if !errors.As(err, &publicError) || publicError.Kind != KindUsage {
		t.Fatalf("error = %v, want a usage error", err)
	}
}

func TestEngineStateAccounting(t *testing.T) {
	engine, err := NewEngine(Config{})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	if engine.stateLimit != MaxEngineStateUnits {
		t.Fatalf("default state limit = %d, want %d", engine.stateLimit, MaxEngineStateUnits)
	}

	if got := engine.interpreter.StateUnits(); got != 0 {
		t.Fatalf("initial state units = %d, want 0", got)
	}

	if _, err := engine.RunSource("simpan x = 1", "one.basa"); err != nil {
		t.Fatalf("global: %v", err)
	}

	if got, want := engine.interpreter.StateUnits(), 2; got != want {
		t.Fatalf("after global = %d, want %d", got, want)
	}

	if _, err := engine.RunSource("fungsi f(a, b) { }", "two.basa"); err != nil {
		t.Fatalf("function: %v", err)
	}

	if got, want := engine.interpreter.StateUnits(), 6; got != want {
		t.Fatalf("after function = %d, want %d", got, want)
	}

	if _, err := engine.RunSource("simpan x = 2", "three.basa"); err != nil {
		t.Fatalf("replace global: %v", err)
	}

	if got, want := engine.interpreter.StateUnits(), 6; got != want {
		t.Fatalf("after global replacement = %d, want %d", got, want)
	}

	if _, err := engine.RunSource("fungsi f(a, b) { kembalikan a }", "four.basa"); err != nil {
		t.Fatalf("replace function body: %v", err)
	}

	if got, want := engine.interpreter.StateUnits(), 6; got != want {
		t.Fatalf("after same-signature function replacement = %d, want %d", got, want)
	}

	if _, err := engine.RunSource("fungsi f(a) { }", "five.basa"); err != nil {
		t.Fatalf("replace function signature: %v", err)
	}

	if got, want := engine.interpreter.StateUnits(), 5; got != want {
		t.Fatalf("after function signature replacement = %d, want %d", got, want)
	}
}
