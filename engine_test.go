package emerald_test

import (
	"emerald"
	"emerald/object"
	"fmt"
	"math"
	"testing"
)

func TestEngineExceptionClassName(t *testing.T) {
	for _, parent := range []string{"Exception", "StandardError", "ArgumentError", "TypeError", "NameError", "NoMethodError", "RuntimeError", "LoadError"} {
		for _, tt := range []struct {
			name, source, className, message string
		}{
			{"owner", `raise ` + parent + `, "boom"`, parent, "boom"},
			{"subclass", fmt.Sprintf(`class Custom < %s; end; raise Custom, "boom"`, parent), "Custom", "boom"},
			{"descendant with singleton", fmt.Sprintf(`class Custom < %s; end
				class Child < Custom
					def initialize(message)
						class << self; def marker; 42; end; end
					end
				end
				raise Child, "boom"`, parent), "Child", ""},
		} {
			t.Run(parent+"/"+tt.name, func(t *testing.T) {
				_, err := emerald.New().Eval(tt.source)
				evalErr, ok := err.(emerald.EvalError)
				if !ok || evalErr.ClassName != tt.className || evalErr.Message != tt.message {
					t.Fatalf("error = %#v, want %s: %s", err, tt.className, tt.message)
				}
			})
		}
	}
}

func TestEngineEscapedProcKeepsYield(t *testing.T) {
	engine := emerald.New()

	_, err := engine.Eval(`
		def capture(&block)
			block
		end
		def outer
			capture { yield }
		end
		$saved = outer { 42 }
	`)
	if err != nil {
		t.Fatalf("first eval: %v", err)
	}

	value, err := engine.Eval(`$saved.call`)
	if err != nil {
		t.Fatalf("second eval: %v", err)
	}

	if !value.Is(object.INTEGER_VALUE) || value.Num != 42 {
		t.Fatalf("escaped Proc#call = %s, want 42", value.Inspect())
	}
}

func TestEngineEvalErrorBacktrace(t *testing.T) {
	_, err := emerald.New().EvalFile("main.rb", "def inner\n  raise \"boom\"\nend\n\ndef outer\n  inner\nend\n\nouter\n")
	evalErr, ok := err.(emerald.EvalError)
	if !ok {
		t.Fatalf("expected EvalError, got %T: %v", err, err)
	}

	wantBacktrace := []string{"main.rb:2:in 'inner'", "main.rb:6:in 'outer'", "main.rb:9:in '<main>'"}
	if fmt.Sprint(evalErr.Backtrace) != fmt.Sprint(wantBacktrace) {
		t.Fatalf("backtrace = %q, want %q", evalErr.Backtrace, wantBacktrace)
	}

	wantFull := "main.rb:2:in 'inner': boom (RuntimeError)\n\tfrom main.rb:6:in 'outer'\n\tfrom main.rb:9:in '<main>'"
	if evalErr.FullMessage() != wantFull {
		t.Fatalf("full message = %q, want %q", evalErr.FullMessage(), wantFull)
	}

	if evalErr.Error() != "RuntimeError: boom" {
		t.Fatalf("Error() = %q", evalErr.Error())
	}

	if (emerald.EvalError{ClassName: "Exception", Message: "no frames"}).FullMessage() != "no frames (Exception)" {
		t.Fatal("full message without a backtrace")
	}
}

func TestEngineResultOfReturnFromBlockAtTheTopLevel(t *testing.T) {
	for _, tt := range []struct {
		name, source string
		want         uint64
	}{
		{"in a for loop", "for x in [1, 2]; return x; end", 1},
		{"in a block", "[1].each { return 5 }; 7", 5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			value, err := emerald.New().Eval(tt.source)
			if err != nil {
				t.Fatalf("eval: %v", err)
			}

			if !value.Is(object.INTEGER_VALUE) || value.Num != tt.want {
				t.Fatalf("result = %s, want %d", value.Inspect(), tt.want)
			}
		})
	}
}

// Each Eval parses alone, so the parser must learn earlier top-level locals.
func TestEngineEvalKeepsLocalsForSpacedLeftBracket(t *testing.T) {
	engine := emerald.New()

	for _, source := range []string{"x = [1, 2]", "def size_of(items); items.size; end"} {
		if _, err := engine.Eval(source); err != nil {
			t.Fatalf("eval %q: %v", source, err)
		}
	}

	tests := []struct {
		source string
		want   uint64
	}{
		{"x [1]", 2},
		{"size_of [7, 8, 9].map { |n| n }", 3},
	}

	for _, tt := range tests {
		value, err := engine.Eval(tt.source)
		if err != nil {
			t.Fatalf("eval %q: %v", tt.source, err)
		}

		if !value.Is(object.INTEGER_VALUE) || value.Num != tt.want {
			t.Fatalf("%q = %s, want %d", tt.source, value.Inspect(), tt.want)
		}
	}
}

func TestEngineDividesAfterParenthesisedExpression(t *testing.T) {
	value, err := emerald.New().Eval(`(6.0 - 4.0) / 2.0`)
	if err != nil {
		t.Fatalf("eval: %v", err)
	}

	if !value.Is(object.FLOAT_VALUE) || math.Float64frombits(value.Num) != 1.0 {
		t.Fatalf("result = %s, want 1.0", value.Inspect())
	}
}
