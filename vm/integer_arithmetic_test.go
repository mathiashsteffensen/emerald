package vm

import "testing"

func TestIntegerLeftShift(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{input: "3 << 3", expected: 24},
		{input: "3 << 0", expected: 3},
		{input: "-2 << 2", expected: -8},
		{input: "8 << -1", expected: 4},
		{input: "-8 << -1", expected: -4},
		{input: "1 << nil", expected: "error:TypeError:no implicit conversion of NilClass into Integer"},
	})
}

func TestIntegerArithmetic(t *testing.T) {
	tests := []vmTestCase{
		{"adding", "1 + 2", 3},
		{"subtracting", "1 - 2", -1},
		{"multiplying", "1 * 2", 2},
		{"dividing", "4 / 2", 2},
		{"grouped expression", "5 * (2 + 10)", 60},
		{"negating", "-5", -5},
		{"negating and adding", "-50 + 100 + -50", 0},
		{"mixed", "(5 + 10 * 2 + 15 / 3) * 2 + -10", 50},
		{"modulo", "17 % 5", 2},
		{"negative dividend modulo", "-7 % 3", 2},
		{"power", "2 ** 3", 8},
		{"power right associative", "2 ** 3 ** 2", 512},
		{"unary minus lower than power", "-2 ** 2", -4},
		{"negative exponent", "2 ** -3", 0.125},
		{"power with negative right-associative exponent", "2 ** -2 ** 2", 0.0625},
		{"power higher than multiply", "2 * 3 ** 2", 18},
		{"power higher than modulo", "10 % 3 ** 2", 1},
		{"modulo compound assignment", "x = 17; x %= 5; x", 2},
		{"power compound assignment", "x = 2; x **= 4; x", 16},
		{"modulo compound assignment on setter and hash index", `
			class Box
				attr_accessor :v
				def initialize(v); @v = v; end
			end
			b = Box.new(17)
			b.v %= 5
			h = { a: 17 }
			h[:a] %= 5
			[b.v, h[:a]]
		`, []any{2, 2}},
		{"power compound assignment on setter and hash index", `
			class Box
				attr_accessor :v
				def initialize(v); @v = v; end
			end
			b = Box.new(2)
			b.v **= 4
			h = { a: 2 }
			h[:a] **= 4
			[b.v, h[:a]]
		`, []any{16, 16}},
		{
			"evaluates operands left to right",
			`$order = ""
			def left; $order = $order + "left"; 2; end
			def right; $order = $order + "right"; 1; end
			left > right
			$order`,
			"leftright",
		},
	}
	runVmTests(t, tests)
}
