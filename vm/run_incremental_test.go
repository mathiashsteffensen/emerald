package vm

import (
	"emerald/bytecode"
	"emerald/compiler"
	"emerald/core"
	"emerald/object"
	"emerald/parser"
	"emerald/parser/lexer"
	"testing"
)

// TestRunIncremental runs lines as the REPL does: one compiler, a main frame that starts empty, and the new
// instructions of each line appended to it
func TestRunIncremental(t *testing.T) {
	rt := core.NewRuntime()
	rt.Init()

	comp := compiler.New(nil, rt)
	machine := New("repl.rb", &bytecode.Bytecode{DebugTokens: map[int]lexer.Token{}}, rt)

	lines := []struct {
		input    string
		expected any
	}{
		{`if false then 1 else 2 end`, 2},
		{`begin; raise "first"; rescue; 3; end`, 3},
		{`raise "not rescued"`, "error:RuntimeError:not rescued"},
		{`n = 0; while n < 4; n = n + 1; end; n`, 4},
		{`begin; raise "after an error"; rescue; n + 1; end`, 5},
		{`$log = ""; begin; raise "x"; ensure; $log = "ensure"; end`, "error:RuntimeError:x"},
		{`$log`, "ensure"},
	}

	for _, line := range lines {
		l := lexer.New(lexer.NewInput("repl.rb", line.input))
		p := parser.New(l)
		p.DeclareLocalVariables(rt.Heap.SymbolTable.LocalVariableNames())
		program := p.ParseAST()

		oldInstructionsCount := len(comp.Bytecode().Instructions)
		comp.SetLexer(l)
		comp.Compile(program)
		bc := comp.Bytecode()

		debugTokens := map[int]lexer.Token{}
		for pos, token := range bc.DebugTokens {
			if pos >= oldInstructionsCount {
				debugTokens[pos-oldInstructionsCount] = token
			}
		}

		machine.RunIncremental(bc.Instructions[oldInstructionsCount:], debugTokens, bc.ExceptionTable, 0)

		if exception := rt.Heap.GetGlobalVariableString("$!"); !exception.IsNil() {
			testExpectedObject(t, line.expected, exception, rt)
			rt.Heap.SetGlobalVariableString("$!", object.EmeraldValue{})
			continue
		}

		testExpectedObject(t, line.expected, machine.LastPoppedStackElem(), rt)
	}
}
