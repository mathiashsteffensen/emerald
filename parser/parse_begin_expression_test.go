package parser

import (
	"emerald/parser/ast"
	"testing"
)

func TestParseBeginExpression(t *testing.T) {
	input := `
		begin
			1
		rescue TypeError, ArgumentError => e
			2
		rescue
			3
		ensure
			4
		end
	`

	program := testParseAST(t, input)

	expectStatementLength(t, program.Statements, 1)

	testExpressionStatement(t, program.Statements[0], func(begin *ast.BeginExpression) {
		expectStatementLength(t, begin.Body.Statements, 1)

		if len(begin.RescueBlocks) != 2 {
			t.Fatalf("expected 2 rescue clauses, got=%d", len(begin.RescueBlocks))
		}

		if err := testRescueBlock(begin.RescueBlocks[0], 1, "e", "TypeError", "ArgumentError"); err != nil {
			t.Error(err)
		}

		testRescueBlockWithoutVariable(t, begin.RescueBlocks[1], 1)

		expectStatementLength(t, begin.EnsureBlock.Body.Statements, 1)
	})
}

func TestParseBeginExpressionWithoutClauses(t *testing.T) {
	program := testParseAST(t, "value = begin; 1; 2; end")

	expectStatementLength(t, program.Statements, 1)

	testExpressionStatement(t, program.Statements[0], func(assignment *ast.AssignmentExpression) {
		testExpression(t, assignment.Value, func(begin *ast.BeginExpression) {
			expectStatementLength(t, begin.Body.Statements, 2)

			if len(begin.RescueBlocks) != 0 || begin.EnsureBlock != nil {
				t.Errorf("expected no rescue or ensure clause, got=%s", begin.String(0))
			}
		})
	})
}

func TestParseRescueClauseOnOneLine(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		errorClasses []string
	}{
		{"without error classes", "begin; 1; rescue; 2; end", nil},
		{"with error classes", "begin; 1; rescue TypeError, ArgumentError; 2; end", []string{"TypeError", "ArgumentError"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program := testParseAST(t, tt.input)

			testExpressionStatement(t, program.Statements[0], func(begin *ast.BeginExpression) {
				// The body is the `2` alone: the last error class is not a statement of it
				testRescueBlockWithoutVariable(t, begin.RescueBlocks[0], 1, tt.errorClasses...)
			})
		})
	}
}

func TestParseRescueErrorClassesOnSeveralLines(t *testing.T) {
	program := testParseAST(t, "begin\n1\nrescue TypeError,\n  ArgumentError => e\n2\nend")

	testExpressionStatement(t, program.Statements[0], func(begin *ast.BeginExpression) {
		if err := testRescueBlock(begin.RescueBlocks[0], 1, "e", "TypeError", "ArgumentError"); err != nil {
			t.Error(err)
		}
	})
}

func testRescueBlockWithoutVariable(t *testing.T, actual *ast.RescueBlock, statements int, errorClasses ...string) {
	t.Helper()

	if actual.ErrorVarName != nil {
		t.Errorf("expected no error variable, got=%s", actual.ErrorVarName.String(0))
	}

	if len(actual.CaughtErrorClasses) != len(errorClasses) {
		t.Fatalf("wrong number of error classes, want=%d got=%d", len(errorClasses), len(actual.CaughtErrorClasses))
	}

	for i, class := range actual.CaughtErrorClasses {
		if class.String(0) != errorClasses[i] {
			t.Errorf("wrong error class %d, want=%s got=%s", i, errorClasses[i], class.String(0))
		}
	}

	expectStatementLength(t, actual.Body.Statements, statements)
}

func TestParseBeginEndWhile(t *testing.T) {
	tests := []struct {
		input     string
		bodyFirst bool
	}{
		{"begin; work; end while busy", true},
		{"begin; work; end until busy", true},
		{"work while busy", false},
	}

	for _, tt := range tests {
		program := testParseAST(t, tt.input)

		testExpressionStatement(t, program.Statements[0], func(loop *ast.WhileExpression) {
			if loop.BodyFirst != tt.bodyFirst {
				t.Errorf("%q: wrong BodyFirst, want=%v got=%v", tt.input, tt.bodyFirst, loop.BodyFirst)
			}
		})
	}
}

func TestParseUnterminatedBeginExpression(t *testing.T) {
	testParseError(t, "begin; 1", "syntax error, unexpected end-of-input")
	testParseError(t, "begin; 1; rescue; 2", "syntax error, unexpected end-of-input")
}
