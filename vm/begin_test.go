package vm

import "testing"

func TestBeginExpression(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{name: "value of the body", input: "begin; 1; 2; end", expected: 2},
		{name: "empty", input: "begin; end", expected: nil},
		{name: "rescue clause gives the value", input: `begin; raise "boom"; 1; rescue; 2; end`, expected: 2},
		{name: "no error skips the rescue clause", input: "begin; 5; rescue; 6; end", expected: 5},
		{name: "empty rescue clause", input: `begin; raise "boom"; rescue; end`, expected: nil},
		{name: "rescued error", input: `begin; raise "boom"; rescue => e; e.message; end`, expected: "boom"},
		{
			name:     "rescue clause by class",
			input:    `begin; raise TypeError, "tt"; rescue ArgumentError; "arg"; rescue TypeError => e; "type " + e.message; end`,
			expected: "type tt",
		},
		{name: "rescue clause by superclass", input: `begin; raise ArgumentError, "x"; rescue StandardError => e; e.message; end`, expected: "x"},
		{name: "error class is not the clause's value", input: `begin; raise TypeError, "tt"; rescue TypeError; end`, expected: nil},
		{
			name:     "error from a method call",
			input:    `def thrower; raise ArgumentError, "deep"; end; begin; thrower; rescue ArgumentError => e; e.message; end`,
			expected: "deep",
		},
		{
			name:     "error from a block given to a native method",
			input:    `begin; [1, 2].each { |v| raise "in block " + v.to_s }; rescue => e; e.message; end`,
			expected: "in block 1",
		},
		{name: "unmatched error leaves the block", input: `begin; raise TypeError, "tt"; rescue ArgumentError; 1; end`, expected: "error:TypeError:tt"},
		{name: "execution continues after the block", input: `x = begin; raise "boom"; rescue; 1; end; x + 1`, expected: 2},
		{name: "locals are those of the enclosing scope", input: `x = 0; begin; x = 1; y = 5; raise "boom"; rescue; x = x + 10; end; x + y`, expected: 16},
		{name: "keeps the operands before it", input: `1 + begin; raise "x"; rescue; 2; end`, expected: 3},
		{
			name:     "as a method argument",
			input:    `def add(a, b, c); a + b + c; end; add(1, begin; raise "x"; rescue; 10; end, 100)`,
			expected: 111,
		},
		{name: "in an array literal", input: `[1, begin; raise "x"; rescue; 2; end, 3]`, expected: []any{1, 2, 3}},
		{name: "with ||=", input: `memo = nil; memo ||= begin; 42; end; memo ||= begin; 43; end; memo`, expected: 42},
		{name: "as the value of a method", input: `def m; begin; raise "boom"; rescue => e; e.message; end; end; m`, expected: "boom"},
		{name: "nested, the inner block handles the error", input: `begin; begin; raise "x"; rescue; 1; end; rescue; 2; end`, expected: 1},
		{
			name:     "nested, the outer block handles an error the inner does not",
			input:    `begin; begin; raise TypeError, "x"; rescue ArgumentError; 1; end; rescue TypeError; 2; end`,
			expected: 2,
		},
		{name: "error raised in a rescue clause", input: `begin; begin; raise "first"; rescue; raise "second"; end; rescue => e; e.message; end`, expected: "second"},
		{name: "error in a class body restores self", input: `begin; class Foo; raise "x"; end; rescue; self.to_s; end`, expected: "main"},
		{
			name:     "in recursion each call has its own block",
			input:    `def depth(n); begin; raise "bottom" if n == 0; depth(n - 1) + 1; rescue; 0; end; end; depth(5)`,
			expected: 5,
		},
		{name: "error in a block's begin", input: `[1, 2].map { |v| begin; raise "x" if v == 1; v * 10; rescue; -1; end }`, expected: []any{-1, 20}},
		{name: "method rescue handles what the block does not", input: `def m; begin; raise TypeError, "x"; rescue ArgumentError; 1; end; rescue TypeError; 2; end; m`, expected: 2},
	})
}

func TestBeginEnsure(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{
			name:     "runs after the body, which gives the value",
			input:    `$log = ""; value = begin; $log = $log + "body "; 10; ensure; $log = $log + "ensure"; 20; end; $log + " " + value.to_s`,
			expected: "body ensure 10",
		},
		{
			name:     "runs after a rescue clause",
			input:    `$log = ""; begin; raise "boom"; rescue; $log = $log + "rescue "; ensure; $log = $log + "ensure"; end; $log`,
			expected: "rescue ensure",
		},
		{
			name:     "runs before an error leaves the block",
			input:    `$log = ""; begin; begin; raise "inner"; ensure; $log = $log + "ensure "; end; rescue => e; $log = $log + e.message; end; $log`,
			expected: "ensure inner",
		},
		{
			name: "runs when no rescue clause matches",
			input: `$log = ""
				begin
					begin; raise TypeError, "tt"; rescue ArgumentError; $log = "wrong"; ensure; $log = $log + "ensure "; end
				rescue TypeError => e
					$log = $log + e.message
				end
				$log`,
			expected: "ensure tt",
		},
		{
			name: "runs when a rescue clause raises",
			input: `$log = ""
				begin
					begin; raise "first"; rescue; raise "second"; ensure; $log = $log + "ensure "; end
				rescue => e
					$log = $log + e.message
				end
				$log`,
			expected: "ensure second",
		},
		{
			name:     "an error raised in it replaces the first",
			input:    `begin; begin; raise "first"; ensure; raise "from ensure"; end; rescue => e; e.message; end`,
			expected: "from ensure",
		},
		{name: "an error that nothing rescues", input: `begin; raise ArgumentError, "x"; ensure; 1; end`, expected: "error:ArgumentError:x"},
		{
			name:     "keeps the operands before the block",
			input:    `$log = ""; def add(a, b, c); a + b + c; end; add(1, begin; 10; ensure; $log = "ensure"; end, 100).to_s + " " + $log`,
			expected: "111 ensure",
		},
		{
			name:     "runs before a return",
			input:    `$log = ""; def m; begin; return "returned"; ensure; $log = $log + "ensure"; end; "not reached"; end; m + " " + $log`,
			expected: "returned ensure",
		},
		{
			name:     "runs before a return in a rescue clause",
			input:    `$log = ""; def m; begin; raise "boom"; rescue; return "from rescue"; ensure; $log = $log + "ensure"; end; end; m + " " + $log`,
			expected: "from rescue ensure",
		},
		{
			name: "nested clauses run innermost first before a return",
			input: `$log = ""
				def m
					begin
						begin; return "deep"; ensure; $log = $log + "inner "; end
					ensure
						$log = $log + "outer"
					end
				end
				m + " " + $log`,
			expected: "deep inner outer",
		},
		{
			name: "then the ensure clause of the method runs",
			input: `$log = ""
				def m
					begin; return "value"; ensure; $log = $log + "block "; end
				ensure
					$log = $log + "method"
				end
				m + " " + $log`,
			expected: "value block method",
		},
		{
			name: "runs in every call that an error leaves",
			input: `$count = 0
				def depth(n)
					begin; raise "bottom" if n == 0; depth(n - 1); ensure; $count = $count + 1; end
				end
				begin; depth(4); rescue => e; e.message + " " + $count.to_s; end`,
			expected: "bottom 5",
		},
		{
			name: "an ensure clause in one that a return started",
			input: `$log = ""
				def m
					begin
						return "value"
					ensure
						begin
							begin; raise "x"; ensure; $log = $log + "inner "; end
						rescue
							$log = $log + "rescued"
						end
					end
				end
				m + " " + $log`,
			expected: "value inner rescued",
		},
		{
			name: "next in a loop in an ensure clause that a return started",
			input: `$log = ""
				def m
					return "value"
				ensure
					i = 0
					while i < 2
						i = i + 1
						begin; next; ensure; $log = $log + "ensure" + i.to_s + " "; end
					end
				end
				m + " " + $log`,
			expected: "value ensure1 ensure2 ",
		},
		{
			name:     "runs when a block in it returns from the method",
			input:    `$log = ""; def m; begin; [1].each { |v| return 5 }; ensure; $log = "ensure"; end; 6; end; m.to_s + " " + $log`,
			expected: "5 ensure",
		},
		{
			name:     "runs when a block breaks out of it",
			input:    `$log = ""; [1, 2].each { |v| begin; break; ensure; $log = $log + "ensure" + v.to_s; end }; $log`,
			expected: "ensure1",
		},
		{
			name:     "next in a block runs it",
			input:    `$log = ""; [1, 2].each { |v| begin; next if v == 1; $log = $log + "body "; ensure; $log = $log + "ensure" + v.to_s + " "; end }; $log`,
			expected: "ensure1 body ensure2 ",
		},
	})
}

func TestBeginInLoops(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{
			name: "break and next run the ensure clause",
			input: `$log = ""
				i = 0
				while i < 5
					i = i + 1
					begin
						next if i == 2
						break if i == 4
						$log = $log + "body" + i.to_s + " "
					ensure
						$log = $log + "ensure" + i.to_s + " "
					end
				end
				$log + i.to_s`,
			expected: "body1 ensure1 ensure2 body3 ensure3 ensure4 4",
		},
		{
			name:     "the break value passes the ensure clause",
			input:    `$log = ""; value = while true; begin; break "broke"; ensure; $log = "ensure"; end; end; value + " " + $log`,
			expected: "broke ensure",
		},
		{
			name: "nested ensure clauses run innermost first",
			input: `$log = ""
				k = 0
				while k < 3
					k = k + 1
					begin
						begin
							next if k == 1
							break if k == 3
						ensure
							$log = $log + "inner" + k.to_s + " "
						end
					ensure
						$log = $log + "outer" + k.to_s + " "
					end
					$log = $log + "end" + k.to_s + " "
				end
				$log`,
			expected: "inner1 outer1 inner2 outer2 end2 inner3 outer3 ",
		},
		{
			name: "next in a rescue clause",
			input: `$log = ""
				j = 0
				while j < 3
					j = j + 1
					begin
						raise "odd" if j == 2
						$log = $log + "ok" + j.to_s + " "
					rescue => e
						$log = $log + e.message + " "
						next
					end
					$log = $log + "end" + j.to_s + " "
				end
				$log`,
			expected: "ok1 end1 odd ok3 end3 ",
		},
		{
			name: "a loop inside the block does not run the ensure clause on break or next",
			input: `$log = ""
				q = 0
				begin
					while q < 3
						q = q + 1
						next if q == 1
						break if q == 2
					end
				ensure
					$log = $log + "ensure" + q.to_s
				end
				$log`,
			expected: "ensure2",
		},
	})
}

func TestBeginEndWhile(t *testing.T) {
	runVmTests(t, []vmTestCase{
		{name: "runs the body before the first check", input: "n = 10; begin; n = n + 1; end while n < 3; n", expected: 11},
		{name: "repeats while the condition holds", input: "n = 0; begin; n = n + 1; end while n < 3; n", expected: 3},
		{name: "until", input: "m = 0; begin; m = m + 1; end until m >= 3; m", expected: 3},
		{name: "another expression is checked first", input: "t = 10; t = t + 1 while t < 3; t", expected: 10},
	})
}
