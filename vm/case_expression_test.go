package vm

import "testing"

func TestCaseExpression(t *testing.T) {
	tests := []vmTestCase{
		{name: "regexp match", input: `case "abc"; when /b/; true; else; false; end`, expected: true},
		{name: "regexp miss", input: `/x/ === "abc"`, expected: false},
		{name: "regexp non-string", input: `/x/ === nil`, expected: false},
		{name: "semicolon before else body", input: "case 2; when 1; 3; else; 4; end", expected: 4},
		{name: "empty else body", input: "case 2; when 1; 3; else; end", expected: nil},
		{name: "then", input: "case 2 when 1 then 3 when 2 then 4 else 5 end", expected: 4},
		{name: "then with an else", input: "case 9 when 1 then 3 else 5 end", expected: 5},
		{name: "then after a newline", input: "case 2\nwhen 2\nthen 4\nend", expected: 4},
		{
			name:     "then with method calls on one line",
			input:    "def one; 1; end; def other; 9; end; case 7 when 1 then one else other end",
			expected: 9,
		},
		{name: "string match", input: `case "a"; when "b"; 1; when "a"; 2; else; 3; end`, expected: 2},
		{name: "string miss", input: `case "a"; when "b"; 1; else; 3; end`, expected: 3},
		{name: "symbol match", input: "case :a; when :b; 1; when :a; 2; else; 3; end", expected: 2},
		{name: "nil match", input: "case nil; when nil; 1; else; 3; end", expected: 1},
		{name: "float matches an equal integer", input: "case 2; when 2.0; 1; else; 3; end", expected: 1},
		{
			input: `
				case 2
				when Integer
					1
				else
					3
				end
			`,
			expected: 1,
		},
		{
			input: `
				case 2
				when String
					1
				else
					3
				end
			`,
			expected: 3,
		},
		{
			input: `
				case 11
				when String
					1
				when Integer
					2
				else
					3
				end
			`,
			expected: 2,
		},
	}

	runVmTests(t, tests)
}
