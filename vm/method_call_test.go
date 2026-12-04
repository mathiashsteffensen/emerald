package vm

import "testing"

func TestConstructorKeywordBinding(t *testing.T) {
	runVmTests(t, []vmTestCase{{input: `
		class Pair
			def initialize(left:, right:); @left = left; @right = right; end
			def values; [@left, @right]; end
		end
		Pair.new(right: 2, left: 1).values
	`, expected: []any{1, 2}}})
}

func TestKeywordValidation(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{input: "f(left: 1)", expected: "error:ArgumentError:missing keyword: :right"},
		{input: "f(left: 1, right: 2, extra: 3)", expected: "error:ArgumentError:unknown keyword: :extra"},
		{input: "f(right: 2, left: nil)", expected: []any{nil, 2}},
		{input: "f(right: 2, left: 1)", expected: []any{1, 2}},
		{input: "left = 1; right = 2; f(left:, right:)", expected: []any{1, 2}},
		{input: "def right; 3; end; left = 1; f right:, left:", expected: []any{1, 3}},
		{input: "left = 1; f(right: 2, left:)", expected: []any{1, 2}},
		{input: "def g; left = 1; right = 2; f left:, right:\nend; g", expected: []any{1, 2}},
		{input: "left = 1; right = 2; if true\nf left:, right:\nelse\nnil\nend", expected: []any{1, 2}},
		{input: "left = 1; right = 2; case 1\nwhen 1\nf left:, right:\nwhen 2\nnil\nend", expected: []any{1, 2}},
	}, "def f(left:, right:); [left, right]; end")
}

func TestCapturedLocalMutation(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{name: "captured sum", input: `
			def sum(values)
				total = 0
				values.each { |n| total += n }
				total
			end
			[sum([1, 2, 3]), sum([4, 5])]
		`, expected: []any{6, 9}},
		{name: "nested capture", input: `
			def f
				n = 0
				[1, 2].each { |a| [3, 4].each { |b| n += a + b } }
				n
			end
			f
		`, expected: 20},
		{name: "escaped sibling closures share updates", input: `
			class Counter
				[10].each do |n|
					define_method(:increment) { n += 1 }
					define_method(:value) { n }
					n = 20
				end
			end
			counter = Counter.new
			[counter.increment, counter.increment, counter.value]
		`, expected: []any{21, 22, 22}},
	})
}

func TestMethodDefinitionWithoutParentheses(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{
			name: "single argument",
			input: `def greet name
				"Hello, " + name
			end
			greet("Ruby")`,
			expected: "Hello, Ruby",
		},
		{
			name: "multiple arguments",
			input: `def add left, right
				left + right
			end
			add(3, 4)`,
			expected: 7,
		},
		{
			name:     "multiple arguments on one line",
			input:    "def add left, right; left + right; end\nadd(3, 4)",
			expected: 7,
		},
		{
			name: "positional and keyword arguments",
			input: `def greet name, greeting:
				greeting + name
			end
			greet("Ruby", greeting: "Hello, ")`,
			expected: "Hello, Ruby",
		},
		{
			name: "setter",
			input: `class Box
				def value= value
					@value = value
				end
				def value
					@value
				end
			end
			box = Box.new
			box.value = 3
			box.value`,
			expected: 3,
		},
	})
}

func TestMethodCall(t *testing.T) {
	tests := []vmTestCase{
		{
			name:     "built in instance method",
			input:    `"string".to_sym`,
			expected: ":string",
		},
		{
			name: "creating instance and instance method",
			input: `
			class Greeter
				def hello
					"hello"
				end
			end
		
			instance = Greeter.new
		
			instance.hello
			`,
			expected: "hello",
		},
		{
			name: "creating class with static method",
			input: `
			class Greeter
				class << self
					def hello
						"hello"
					end
				end
			end
		
			Greeter.hello
			`,
			expected: "hello",
		},
		{
			name:     "passing a block to a builtin method",
			input:    "[0,1,2].map { |i| i }",
			expected: []any{0, 1, 2},
		},
		{
			name:     "passing a block to a builtin method v2",
			input:    "[0,1,2].map { |i| i + 2 }",
			expected: []any{2, 3, 4},
		},
		{
			name: "calling a top level method within a block passed to a builtin method",
			input: `
			def add_two(n); n + 2; end
			[0,1,2].map { |i| add_two(i) }`,
			expected: []any{2, 3, 4},
		},
		{
			name: "calling a top level method within a block passed to a builtin method",
			input: `
			def add_two(n); n + 2; end
			[0,1,2].map { |i| add_two(i) }.sum`,
			expected: 9,
		},
		{
			name: "calling a method with a receiver within a block passed to a builtin method",
			input: `
			class Calculator
				def add_two(n); n + 2; end
				class << self
					def instance; new; end
				end
			end
			[0,1,2].map { |i| Calculator.instance.add_two(i) }.sum`,
			expected: 9,
		},
		{
			name: "closure test",
			input: `
				class MyClass
					[:one, :two, :three].each do |lvl|
						define_method(lvl) do |other_val|
							lvl
						end
					end
				end
		
				MyClass.new.one(:two)
			`,
			expected: ":one",
		},
		{
			input:    "Object.new",
			expected: "instance:Object",
		},
		{
			input: `
			module MyMod
				def hello
					"Hello"
				end
			end

			class MyClass
				include(MyMod)
			end

			MyClass.new.hello`,
			expected: "Hello",
		},
		{
			name: "keyword arguments",
			input: `
					def m(n:, o:)
						n
					end
					m(o: 3, n: 1)
				`,
			expected: 1,
		},
	}

	runVmTests(t, tests)
}
