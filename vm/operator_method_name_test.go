package vm

import "testing"

// Operator tokens and operator characters without a token must work as method names.
func TestOperatorCharactersWithoutTokenAsMethodNames(t *testing.T) {
	setup := `
		class Foo
			def %(o)
				o * 10
			end

			def **(o)
				o * 20
			end

			def ~
				7
			end

			def ^(o)
				o + 1
			end
		end

		f = Foo.new
	`

	tests := []vmTestCase{
		{name: "def % called with f.%(4)", input: "f.%(4)", expected: 40},
		{name: "def % called as infix f % 4", input: "f % 4", expected: 40},
		{name: "def ** called with f.**(4)", input: "f.**(4)", expected: 80},
		{name: "def ** called as infix f ** 4", input: "f ** 4", expected: 80},
		{name: "def ~ called with f.~", input: "f.~", expected: 7},
		{name: "def ^ called with f.^(1)", input: "f.^(1)", expected: 2},
	}

	runVmTests(t, tests, setup)
}
