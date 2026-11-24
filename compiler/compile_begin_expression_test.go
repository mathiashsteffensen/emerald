package compiler

import (
	"emerald/bytecode"
	"emerald/core"
	"reflect"
	"testing"
)

func TestCompileBeginExpression(t *testing.T) {
	tests := []struct {
		name                   string
		input                  string
		expectedInstructions   []bytecode.Instructions
		expectedExceptionTable []bytecode.ExceptionTableEntry
	}{
		{
			name:  "without clauses is its body",
			input: "begin; 1; 2; end",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpPushConstant, 1),
				bytecode.Make(bytecode.OpPop),
			},
		},
		{
			name:  "rescue clauses protect the body",
			input: "begin; 1; rescue TypeError => e; 2; rescue; 3; end",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpEnterBegin),
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpJump, 21),
				bytecode.Make(bytecode.OpRescuedError),
				bytecode.Make(bytecode.OpSetGlobal, 0),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpPushConstant, 1),
				bytecode.Make(bytecode.OpJump, 21),
				bytecode.Make(bytecode.OpPushConstant, 2),
				bytecode.Make(bytecode.OpPop),
			},
			expectedExceptionTable: []bytecode.ExceptionTableEntry{
				{StartIP: 0, EndIP: 3, HandlerIP: 7, CaughtErrorClasses: []string{"TypeError"}, Begin: true},
				{StartIP: 0, EndIP: 3, HandlerIP: 18, Begin: true},
			},
		},
		{
			name:  "ensure clause is compiled for a normal end and for every other way out",
			input: "begin; 1; rescue; 2; ensure; 3; end",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpEnterBegin),
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpJump, 10),
				bytecode.Make(bytecode.OpPushConstant, 1),
				bytecode.Make(bytecode.OpPushConstant, 2),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJump, 24),
				bytecode.Make(bytecode.OpPushConstant, 3),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpEnsureEnd, 17),
				bytecode.Make(bytecode.OpPop),
			},
			expectedExceptionTable: []bytecode.ExceptionTableEntry{
				{StartIP: 0, EndIP: 3, HandlerIP: 7, Begin: true},
				{StartIP: 0, EndIP: 9, HandlerIP: 17, Ensure: true, Begin: true},
			},
		},
		{
			name:  "inner block comes first in the exception table",
			input: "begin; begin; 1; rescue; 2; end; rescue; 3; end",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpEnterBegin),
				bytecode.Make(bytecode.OpEnterBegin),
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpJump, 11),
				bytecode.Make(bytecode.OpPushConstant, 1),
				bytecode.Make(bytecode.OpJump, 17),
				bytecode.Make(bytecode.OpPushConstant, 2),
				bytecode.Make(bytecode.OpPop),
			},
			expectedExceptionTable: []bytecode.ExceptionTableEntry{
				{StartIP: 1, EndIP: 4, HandlerIP: 8, Begin: true},
				{StartIP: 0, EndIP: 10, HandlerIP: 14, Begin: true},
			},
		},
		{
			name:  "break that leaves an ensure clause runs it first",
			input: "while true; begin; break; ensure; 1; end; end",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpTrue),
				bytecode.Make(bytecode.OpJumpNotTruthy, 28),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpEnterBegin),
				bytecode.Make(bytecode.OpNull),
				bytecode.Make(bytecode.OpJumpAfterEnsure, 29),
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJump, 24),
				bytecode.Make(bytecode.OpPushConstant, 1),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpEnsureEnd, 17),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJump, 0),
				bytecode.Make(bytecode.OpNull),
				bytecode.Make(bytecode.OpPop),
			},
			expectedExceptionTable: []bytecode.ExceptionTableEntry{
				{StartIP: 5, EndIP: 9, HandlerIP: 17, Ensure: true, Begin: true},
			},
		},
		{
			name:  "next that leaves an ensure clause runs it first",
			input: "while true; begin; next; ensure; 1; end; end",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpTrue),
				bytecode.Make(bytecode.OpJumpNotTruthy, 29),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpEnterBegin),
				bytecode.Make(bytecode.OpNull),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJumpAfterEnsure, 0),
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJump, 25),
				bytecode.Make(bytecode.OpPushConstant, 1),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpEnsureEnd, 18),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJump, 0),
				bytecode.Make(bytecode.OpNull),
				bytecode.Make(bytecode.OpPop),
			},
			expectedExceptionTable: []bytecode.ExceptionTableEntry{
				{StartIP: 5, EndIP: 10, HandlerIP: 18, Ensure: true, Begin: true},
			},
		},
		{
			name:  "break of a loop inside the block jumps as usual",
			input: "begin; while true; break; end; ensure; 1; end",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpEnterBegin),
				bytecode.Make(bytecode.OpTrue),
				bytecode.Make(bytecode.OpJumpNotTruthy, 13),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpNull),
				bytecode.Make(bytecode.OpJump, 14),
				bytecode.Make(bytecode.OpJump, 1),
				bytecode.Make(bytecode.OpNull),
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJump, 28),
				bytecode.Make(bytecode.OpPushConstant, 1),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpEnsureEnd, 21),
				bytecode.Make(bytecode.OpPop),
			},
			expectedExceptionTable: []bytecode.ExceptionTableEntry{
				{StartIP: 0, EndIP: 13, HandlerIP: 21, Ensure: true, Begin: true},
			},
		},
		{
			name:  "begin ... end while runs the body before the first check",
			input: "begin; 1; end while false",
			expectedInstructions: []bytecode.Instructions{
				bytecode.Make(bytecode.OpJump, 8),
				bytecode.Make(bytecode.OpFalse),
				bytecode.Make(bytecode.OpJumpNotTruthy, 15),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpPushConstant, 0),
				bytecode.Make(bytecode.OpPop),
				bytecode.Make(bytecode.OpJump, 3),
				bytecode.Make(bytecode.OpNull),
				bytecode.Make(bytecode.OpPop),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, program := parse(tt.input)

			rt := core.NewRuntime()
			rt.Init()

			compiler := New(l, rt)
			compiler.Compile(program)

			compiled := compiler.Bytecode()

			if err := testInstructions(tt.expectedInstructions, compiled.Instructions); err != nil {
				t.Error(err)
			}

			if !reflect.DeepEqual(compiled.ExceptionTable, tt.expectedExceptionTable) {
				t.Errorf("wrong exception table.\nwant=%+v\ngot=%+v", tt.expectedExceptionTable, compiled.ExceptionTable)
			}
		})
	}
}
