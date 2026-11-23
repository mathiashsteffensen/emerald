package core_test

import "testing"

func TestObject_to_s(t *testing.T) {
	tests := []coreTestCase{
		{
			input:    "to_s",
			expected: "main",
		},
	}

	runCoreTests(t, tests)
}

func TestObject_equals(t *testing.T) {
	tests := []coreTestCase{
		{
			input:    "Object.new == Object.new",
			expected: false,
		},
		{
			input:    "obj = Object.new; obj == obj",
			expected: true,
		},
		{
			input:    "Object.new != Object.new",
			expected: true,
		},
		{
			input:    "obj = Object.new; obj != obj",
			expected: false,
		},
		{
			name:     "!= is the opposite of a custom ==",
			input:    "class AlwaysEqual; def ==(other); true; end; end; AlwaysEqual.new != AlwaysEqual.new",
			expected: false,
		},
	}

	runCoreTests(t, tests)
}

func TestObject_case_equals(t *testing.T) {
	tests := []coreTestCase{
		{
			input:    "obj = Object.new; obj === obj",
			expected: true,
		},
		{
			input:    "Object.new === Object.new",
			expected: false,
		},
		{
			name:     "=== uses a custom ==",
			input:    "class AlwaysEqual; def ==(other); true; end; end; AlwaysEqual.new === 1",
			expected: true,
		},
		{
			input:    `"a" === "a"`,
			expected: true,
		},
		{
			input:    `"a" === "b"`,
			expected: false,
		},
		{
			input:    ":a === :a",
			expected: true,
		},
		{
			input:    "nil === nil",
			expected: true,
		},
		{
			input:    "nil === false",
			expected: false,
		},
		{
			input:    "2.0 === 2",
			expected: true,
		},
		{
			name:     "NaN === NaN",
			input:    "(0.0 / 0.0) === (0.0 / 0.0)",
			expected: false,
		},
		{
			input:    "[1, 2] === [1, 2]",
			expected: true,
		},
		{
			input:    "Object.new.===()",
			expected: "error:ArgumentError:wrong number of arguments (given 0, expected 1)",
		},
	}

	runCoreTests(t, tests)
}
