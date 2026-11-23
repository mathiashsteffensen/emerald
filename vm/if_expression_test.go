package vm

import "testing"

func TestEmptyConditionalBodies(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{input: "if true; end", expected: nil},
		{input: "if false; 1; else; end", expected: nil},
		{input: "if false; 1; elsif true; end", expected: nil},
		{input: "unless false; end", expected: nil},
	})
}

func TestConditionalsWithThen(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{input: "if true then 1 else 2 end", expected: 1},
		{input: "if false then 1 elsif true then 3 else 2 end", expected: 3},
		{input: "if true\nthen 1\nend", expected: 1},
		{input: "unless false then 1 else 2 end", expected: 1},
		{
			name:     "method calls on one line",
			input:    "def one; 1; end; def two; 2; end; def three; 3; end; if false then one elsif false then two else three end",
			expected: 3,
		},
	})
}

func TestIfExpression(t *testing.T) {
	tests := []vmTestCase{
		{
			input: `
				if true
					2
				elsif false
					3
				end
			`,
			expected: 2,
		},
		{
			input: `
				if false
					2
				elsif true
					3
				end
			`,
			expected: 3,
		},
		{
			input: `
				if false
					2
				elsif false
					3
				else
					4
				end
			`,
			expected: 4,
		},
	}

	runVmTests(t, tests)
}
