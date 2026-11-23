package core_test

import "testing"

func TestFloat_to_s(t *testing.T) {
	tests := []coreTestCase{
		{
			input:    "3.1415.to_s",
			expected: "3.1415",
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
