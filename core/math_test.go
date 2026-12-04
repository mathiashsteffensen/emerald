package core_test

import (
	"math"
	"testing"
)

func TestMathModule(t *testing.T) {
	tests := []coreTestCase{
		{
			name:     "Math is a Module",
			input:    "Math.class",
			expected: "class:Module",
		},
		{
			name:     "Math::DomainError inherits from StandardError",
			input:    `Math::DomainError.new("out of domain").is_a?(StandardError)`,
			expected: true,
		},
		{
			name:     "Math::DomainError inspect",
			input:    `Math::DomainError.new("out of domain").inspect`,
			expected: "#<Math::DomainError: out of domain>",
		},
		{
			name:     "DomainError is not leaked to top level",
			input:    `DomainError`,
			expected: "error:NameError:uninitialized constant DomainError",
		},
		{
			name: "include Math makes sqrt and log available as private methods",
			input: `
				class Box
					include Math

					def compute
						[sqrt(9), log(8, 2)]
					end
				end

				Box.new.compute
			`,
			expected: []any{3.0, 3.0},
		},
		{
			name: "included Math methods remain private to external callers",
			input: `
				class Box
					include Math
				end

				begin
					Box.new.sqrt(9)
				rescue NoMethodError => e
					e.class.inspect
				end
			`,
			expected: "NoMethodError",
		},
	}

	runCoreTests(t, tests)
}

func TestMath_sqrt(t *testing.T) {
	tests := []coreTestCase{
		{
			name:     "perfect square integer returns Float",
			input:    "Math.sqrt(9)",
			expected: 3.0,
		},
		{
			name:     "non-perfect square integer",
			input:    "Math.sqrt(2)",
			expected: math.Sqrt(2),
		},
		{
			name:     "float argument",
			input:    "Math.sqrt(2.25)",
			expected: 1.5,
		},
		{
			name:     "zero",
			input:    "Math.sqrt(0)",
			expected: 0.0,
		},
		{
			name:     "negative zero returns positive zero",
			input:    "1.0 / Math.sqrt(-0.0)",
			expected: math.Inf(1),
		},
		{
			name:     "positive infinity",
			input:    "Math.sqrt(1.0 / 0.0)",
			expected: math.Inf(1),
		},
		{
			name:     "NaN",
			input:    "Math.sqrt(0.0 / 0.0)",
			expected: math.NaN(),
		},
		{
			name:     "negative integer raises Math::DomainError",
			input:    "Math.sqrt(-1)",
			expected: `error:Math::DomainError:Numerical argument is out of domain - "sqrt"`,
		},
		{
			name:     "negative float raises Math::DomainError",
			input:    "Math.sqrt(-0.5)",
			expected: `error:Math::DomainError:Numerical argument is out of domain - "sqrt"`,
		},
		{
			name:     "negative infinity raises Math::DomainError",
			input:    "Math.sqrt(-1.0 / 0.0)",
			expected: `error:Math::DomainError:Numerical argument is out of domain - "sqrt"`,
		},
		{
			name:     "string raises TypeError",
			input:    `Math.sqrt("4")`,
			expected: "error:TypeError:can't convert String into Float",
		},
		{
			name:     "nil raises TypeError",
			input:    "Math.sqrt(nil)",
			expected: "error:TypeError:can't convert nil into Float",
		},
		{
			name:     "boolean raises TypeError",
			input:    "Math.sqrt(true)",
			expected: "error:TypeError:can't convert true into Float",
		},
		{
			name:     "wrong arity zero args",
			input:    "Math.sqrt()",
			expected: "error:ArgumentError:wrong number of arguments (given 0, expected 1)",
		},
		{
			name:     "wrong arity two args",
			input:    "Math.sqrt(1, 2)",
			expected: "error:ArgumentError:wrong number of arguments (given 2, expected 1)",
		},
	}

	runCoreTests(t, tests)
}

func TestMath_log(t *testing.T) {
	tests := []coreTestCase{
		{
			name:     "log of 1",
			input:    "Math.log(1)",
			expected: 0.0,
		},
		{
			name:     "natural log of 2",
			input:    "Math.log(2)",
			expected: math.Log(2),
		},
		{
			name:     "natural log of e",
			input:    "Math.log(2.718281828459045)",
			expected: 1.0,
		},
		{
			name:     "log with base 2",
			input:    "Math.log(8, 2)",
			expected: 3.0,
		},
		{
			name:     "log with base 10",
			input:    "Math.log(100, 10)",
			expected: 2.0,
		},
		{
			name:     "log with float args",
			input:    "Math.log(9.0, 3.0)",
			expected: 2.0,
		},
		{
			name:     "log of 0 is -Infinity",
			input:    "Math.log(0)",
			expected: math.Inf(-1),
		},
		{
			name:     "log of -0.0 is -Infinity",
			input:    "Math.log(-0.0)",
			expected: math.Inf(-1),
		},
		{
			name:     "log of Infinity is Infinity",
			input:    "Math.log(1.0 / 0.0)",
			expected: math.Inf(1),
		},
		{
			name:     "log of NaN is NaN",
			input:    "Math.log(0.0 / 0.0)",
			expected: math.NaN(),
		},
		{
			name:     "log with base 1 is Infinity",
			input:    "Math.log(8, 1)",
			expected: math.Inf(1),
		},
		{
			name:     "log of 1 with base 1 is NaN",
			input:    "Math.log(1, 1)",
			expected: math.NaN(),
		},
		{
			name:     "log with base 0 is -0.0",
			input:    "1.0 / Math.log(8, 0)",
			expected: math.Inf(-1),
		},
		{
			name:     "negative value raises Math::DomainError",
			input:    "Math.log(-1)",
			expected: `error:Math::DomainError:Numerical argument is out of domain - "log"`,
		},
		{
			name:     "negative infinity value raises Math::DomainError",
			input:    "Math.log(-1.0 / 0.0)",
			expected: `error:Math::DomainError:Numerical argument is out of domain - "log"`,
		},
		{
			name:     "negative base raises Math::DomainError",
			input:    "Math.log(8, -2)",
			expected: `error:Math::DomainError:Numerical argument is out of domain - "log"`,
		},
		{
			name:     "negative value checked before base type",
			input:    `Math.log(-1, "a")`,
			expected: `error:Math::DomainError:Numerical argument is out of domain - "log"`,
		},
		{
			name:     "non-numeric value raises TypeError",
			input:    `Math.log("8")`,
			expected: "error:TypeError:can't convert String into Float",
		},
		{
			name:     "non-numeric base raises TypeError",
			input:    `Math.log(8, "2")`,
			expected: "error:TypeError:can't convert String into Float",
		},
		{
			name:     "nil base raises TypeError",
			input:    "Math.log(8, nil)",
			expected: "error:TypeError:can't convert nil into Float",
		},
		{
			name:     "wrong arity zero args",
			input:    "Math.log()",
			expected: "error:ArgumentError:wrong number of arguments (given 0, expected 1..2)",
		},
		{
			name:     "wrong arity three args",
			input:    "Math.log(1, 2, 3)",
			expected: "error:ArgumentError:wrong number of arguments (given 3, expected 1..2)",
		},
	}

	runCoreTests(t, tests)
}
