package core_test

import (
	"math"
	"testing"
)

func TestFloat_to_s(t *testing.T) {
	tests := []coreTestCase{
		{
			input:    "3.1415.to_s",
			expected: "3.1415",
		},
	}

	runCoreTests(t, tests)
}

func TestFloat_abs(t *testing.T) {
	tests := []coreTestCase{
		{
			name:     "negative float",
			input:    "(-3.5).abs",
			expected: 3.5,
		},
		{
			name:     "positive float",
			input:    "3.5.abs",
			expected: 3.5,
		},
		{
			name:     "zero",
			input:    "0.0.abs",
			expected: 0.0,
		},
		{
			name:     "negative zero becomes positive zero",
			input:    "1.0 / (-0.0).abs",
			expected: math.Inf(1),
		},
		{
			name:     "negative infinity",
			input:    "(-1.0 / 0.0).abs",
			expected: math.Inf(1),
		},
		{
			name:     "NaN",
			input:    "(0.0 / 0.0).abs",
			expected: math.NaN(),
		},
		{
			name:     "wrong arity",
			input:    "1.5.abs(1)",
			expected: "error:ArgumentError:wrong number of arguments (given 1, expected 0)",
		},
	}

	runCoreTests(t, tests)
}

func TestFloat_infix_operators(t *testing.T) {
	tests := []coreTestCase{
		{
			input:    "3.1 <=> 4.2",
			expected: -1,
		},
		{
			input:    "5.1 <=> 4.2",
			expected: 1,
		},
		{
			input:    "4.2 <=> 4.2",
			expected: 0,
		},
		{
			input:    "3.1 <=> nil",
			expected: nil,
		},
		{
			name:     "NaN <=> Float",
			input:    "(0.0 / 0.0) <=> 4.2",
			expected: nil,
		},
		{
			name:     "NaN <=> Integer",
			input:    "(0.0 / 0.0) <=> 4",
			expected: nil,
		},
		{
			input:    "70.0 <=> 100",
			expected: -1,
		},
		{
			input:    "70.0 <=> 70",
			expected: 0,
		},
		{
			input:    "100.0 <=> 70",
			expected: 1,
		},
		{
			input:    "100.0 > 70",
			expected: true,
		},
		{
			input:    "30.0 <= 30",
			expected: true,
		},
		{
			input:    "2.0 == 2",
			expected: true,
		},
		{
			input:    "2.0 != 2",
			expected: false,
		},
		{
			input:    "2.0 != 2.5",
			expected: true,
		},
		{
			input:    "3.1 + 4.2",
			expected: 7.3,
		},
		{
			input:    "3.1 + 4",
			expected: 7.1,
		},
		{
			input:    "4.2 - 3.1",
			expected: 1.1,
		},
		{
			input:    "4.2 - 3",
			expected: 1.2,
		},
		{
			input:    "2.2 * 1.1",
			expected: 2.42,
		},
		{
			input:    "2.2 * 2",
			expected: 4.4,
		},
		{
			input:    "2.2 / 1.1",
			expected: 2.0,
		},
		{
			input:    "2.2 / 2",
			expected: 1.1,
		},
		{
			name:     "positive modulo positive",
			input:    "7.5 % 3",
			expected: 1.5,
		},
		{
			name:     "negative modulo positive",
			input:    "-7.5 % 3",
			expected: 1.5,
		},
		{
			name:     "positive modulo negative",
			input:    "7.5 % -3",
			expected: -1.5,
		},
		{
			name:     "negative modulo negative",
			input:    "-7.5 % -3",
			expected: -1.5,
		},
		{
			name:     "exact float modulo",
			input:    "6.0 % 3.0",
			expected: 0.0,
		},
		{
			name:     "infinity modulo finite",
			input:    "(1.0 / 0.0) % 3",
			expected: math.NaN(),
		},
		{
			name:     "positive modulo infinity",
			input:    "3.0 % (1.0 / 0.0)",
			expected: 3.0,
		},
		{
			name:     "negative modulo infinity",
			input:    "(-3.0) % (1.0 / 0.0)",
			expected: math.Inf(1),
		},
		{
			name:     "positive modulo negative infinity",
			input:    "3.0 % (-1.0 / 0.0)",
			expected: math.Inf(-1),
		},
		{
			name:     "modulo by integer zero",
			input:    "7.5 % 0",
			expected: "error:ZeroDivisionError:divided by 0",
		},
		{
			name:     "modulo by float zero",
			input:    "7.5 % 0.0",
			expected: "error:ZeroDivisionError:divided by 0",
		},
		{
			name:     "modulo coercion error",
			input:    "7.5 % nil",
			expected: "error:TypeError:nil can't be coerced into Float",
		},
		{
			name:     "float power integer",
			input:    "2.0 ** 3",
			expected: 8.0,
		},
		{
			name:     "float power negative integer",
			input:    "2.0 ** -1",
			expected: 0.5,
		},
		{
			name:     "float power float",
			input:    "2.0 ** 0.5",
			expected: math.Sqrt(2),
		},
		{
			name:     "negative float power odd integer",
			input:    "(-2.0) ** 3",
			expected: -8.0,
		},
		{
			name:     "negative float power even integer",
			input:    "(-2.0) ** 2",
			expected: 4.0,
		},
		{
			name:     "float zero power negative",
			input:    "0.0 ** -1",
			expected: math.Inf(1),
		},
		{
			name:     "power coercion error",
			input:    "2.0 ** nil",
			expected: "error:TypeError:nil can't be coerced into Float",
		},
		{
			input:    "3.1 + nil",
			expected: "error:TypeError:nil can't be coerced into Float",
		},
		{
			input:    `3.1 * "2"`,
			expected: "error:TypeError:String can't be coerced into Float",
		},
	}

	runCoreTests(t, tests)
}
