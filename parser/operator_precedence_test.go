package parser

import (
	"testing"
)

func TestOperatorPrecedence(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			"-a * b",
			"((-a) * b)",
		},
		{
			"!-a",
			"(!(-a))",
		},
		{
			"a + b + c",
			"((a + b) + c)",
		},
		{
			"a + b - c",
			"((a + b) - c)",
		},
		{
			"a * b * c",
			"((a * b) * c)",
		},
		{
			"a * b / c",
			"((a * b) / c)",
		},
		{
			"a + b / c",
			"(a + (b / c))",
		},
		{
			"a + b * c + d / e - f",
			"(((a + (b * c)) + (d / e)) - f)",
		},
		{
			"3 + 4; -5 * 5",
			"(3 + 4)\n((-5) * 5)\n",
		},
		{
			"5 > 4 == 3 < 4",
			"((5 > 4) == (3 < 4))",
		},
		{
			"5 < 4 != 3 > 4",
			"((5 < 4) != (3 > 4))",
		},
		{
			"3 + 4 * 5 == 3 * 1 + 4 * 5",
			"((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))",
		},
		{
			"true",
			"true",
		},
		{
			"false",
			"false",
		},
		{
			"3 >= 5 == false",
			"((3 >= 5) == false)",
		},
		{
			"3 < 5 == true",
			"((3 < 5) == true)",
		},
		{
			"3 <= 5 == true",
			"((3 <= 5) == true)",
		},
		{
			"1 + (2 + 3) + 4",
			"((1 + (2 + 3)) + 4)",
		},
		{
			"(5 + 5) * 2",
			"((5 + 5) * 2)",
		},
		{
			"2 / (5 + 5)",
			"(2 / (5 + 5))",
		},
		{
			"(5 + 5) * 2 * (5 + 5)",
			"(((5 + 5) * 2) * (5 + 5))",
		},
		{
			"-(5 + 5)",
			"(-(5 + 5))",
		},
		{
			"!(true == true)",
			"(!(true == true))",
		},
		{
			"a + add(b * c) + d",
			"((a + add((b * c))) + d)",
		},
		{
			"add(a, b, 1, 2 * 3, 4 + 5, add(6, 7 * 8))",
			"add(a, b, 1, (2 * 3), (4 + 5), add(6, (7 * 8)))",
		},
		{
			"add(a + b + c * d / f + g)",
			"add((((a + b) + ((c * d) / f)) + g))",
		},
		{
			"obj.value * 10",
			"((obj.value) * 10)",
		},
		{
			"obj.value.otherValue",
			"((obj.value).otherValue)",
		},
		{
			"obj.value.otherValue",
			"((obj.value).otherValue)",
		},
		{
			"obj.value(a, b).otherValue",
			"((obj.value(a, b)).otherValue)",
		},
		{
			"true && var = 2",
			"(true && (var = 2))",
		},
		{
			"val = 2 && 5",
			"(val = (2 && 5))",
		},
		{
			"true && 2 + 2 == 4",
			"(true && ((2 + 2) == 4))",
		},
		{
			"i = i + 1 while i < 10",
			`while (i < 10)
	(i = (i + 1))
end`,
		},
		{
			"[] << 2",
			"([] << 2)",
		},
		{
			"puts add x, y",
			"puts(add(x, y))",
		},
		{
			"2 ** 3 ** 2",
			"(2 ** (3 ** 2))",
		},
		{
			"-2 ** 2",
			"(-(2 ** 2))",
		},
		{
			"2 ** -3",
			"(2 ** (-3))",
		},
		{
			"2 ** -3 ** 2",
			"(2 ** (-(3 ** 2)))",
		},
		{
			"-2 ** 3 ** 2",
			"(-(2 ** (3 ** 2)))",
		},
		{
			"2 * 3 ** 2",
			"(2 * (3 ** 2))",
		},
		{
			"3 ** 2 * 2",
			"((3 ** 2) * 2)",
		},
		{
			"10 % 3 ** 2",
			"(10 % (3 ** 2))",
		},
		{
			"10 % 3 * 2",
			"((10 % 3) * 2)",
		},
		{
			"10 * 3 % 4",
			"((10 * 3) % 4)",
		},
		{
			"-a % b",
			"((-a) % b)",
		},
		{
			"!a ** 2",
			"((!a) ** 2)",
		},
		{
			"!-a ** 2",
			"(!(-(a ** 2)))",
		},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			program := testParseAST(t, tt.input)

			actual := program.String(0)
			if actual != tt.expected {
				t.Errorf("expected=%q, got=%q", tt.expected, actual)
			}
		})
	}
}
