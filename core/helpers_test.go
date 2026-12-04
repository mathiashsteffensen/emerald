package core_test

import (
	"bytes"
	"emerald/bytecode"
	"emerald/compiler"
	"emerald/core"
	"emerald/object"
	"emerald/parser"
	"emerald/parser/ast"
	"emerald/parser/lexer"
	"emerald/vm"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

type coreTestCase struct {
	name     string
	input    string
	file     string
	expected any
}

func runCoreTests(t *testing.T, tests []coreTestCase, beforeEach ...string) {
	t.Helper()

	beforeScript := bytes.Buffer{}

	for _, s := range beforeEach {
		beforeScript.WriteString(s)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combinedScript := strings.Join([]string{beforeScript.String(), tt.input}, "\n")

			rt := core.NewRuntime()
			rt.Init()
			rt.CompileBlock = func(fileName string, content string) *bytecode.Bytecode {
				return compiler.CompileBlock(fileName, content, rt)
			}
			l, program := parse(t, combinedScript)
			comp := compiler.New(l, rt)

			comp.Compile(program)

			var relativeFilePath string

			if tt.file == "" {
				relativeFilePath = "test.rb"
			} else {
				relativeFilePath = tt.file
			}

			file, err := filepath.Abs(relativeFilePath)
			if err != nil {
				panic(err)
			}

			machine := vm.New(file, comp.Bytecode(), rt)
			machine.Run()

			ensureNoExceptionUnlessExpected(t, tt.expected, rt)

			stackElem := machine.LastPoppedStackElem()
			testExpectedObject(t, tt.expected, stackElem, rt)
		})
	}
}

func ensureNoExceptionUnlessExpected(t *testing.T, expected any, rt *core.Runtime) {
	if expectedString, ok := expected.(string); ok && strings.HasPrefix(expectedString, "error:") {
		return
	}

	exception := rt.Heap.GetGlobalVariableString("$!")

	if !exception.IsNil() {
		err := exception.Heap.(object.EmeraldError)
		t.Fatalf("Unexpected uncaught exception %s (%s)", err.ClassName(), err.Message())
	}
}

func testExpectedObject(
	t *testing.T,
	expected any,
	actual object.EmeraldValue,
	rt *core.Runtime,
) {
	t.Helper()
	switch expected := expected.(type) {
	case int:
		err := testIntegerObject(int64(expected), actual)
		if err != nil {
			t.Errorf("testIntegerObject failed: %s", err)
		}
	case float64:
		err := testFloatObject(expected, actual)
		if err != nil {
			t.Errorf("testFloatObject failed: %s", err)
		}
	case bool:
		err := testBooleanObject(expected, actual, rt)
		if err != nil {
			t.Errorf("testBooleanObject failed: %s", err)
		}
	case string:
		if strings.HasPrefix(expected, ":") {
			err := testSymbolObject(expected[1:], actual)
			if err != nil {
				t.Errorf("testSymbolObject failed: %s", err)
			}
			return
		}

		if strings.HasPrefix(expected, "class:") {
			err := testClassObject(expected[6:], actual, rt)
			if err != nil {
				t.Errorf("testClassObject failed: %s", err)
			}
			return
		}

		if strings.HasPrefix(expected, "module:") {
			err := testModuleObject(expected[7:], actual, rt)
			if err != nil {
				t.Errorf("testModuleObject failed: %s", err)
			}
			return
		}

		if strings.HasPrefix(expected, "instance:") {
			err := testInstanceObject(expected[9:], actual)
			if err != nil {
				t.Errorf("testInstanceObject failed: %s", err)
			}
			return
		}

		if strings.HasPrefix(expected, "error:") {
			err := testErrorObject(expected[6:], rt.Heap.GetGlobalVariableString("$!"))
			if err != nil {
				t.Errorf("testErrorObject failed: %s", err)
			}
			return
		}

		err := testStringObject(expected, actual)
		if err != nil {
			t.Errorf("testStringObject failed: %s", err)
		}
	case []any:
		err := testArrayObject(t, expected, actual, rt)
		if err != nil {
			t.Errorf("testArrayObject failed: %s", err)
		}
	case map[object.EmeraldValue]any:
		err := testHashObject(t, expected, actual, rt)
		if err != nil {
			t.Errorf("testHashObject failed: %s", err)
		}
	case nil:
		if !actual.IsNil() {
			t.Errorf("object is not Null: %T (%+v)", actual, actual)
		}
	default:
		t.Errorf("unsupported expected type: %T", expected)
	}
}

func parse(t *testing.T, input string) (*lexer.Lexer, *ast.AST) {
	t.Helper()

	l := lexer.New(lexer.NewInput("test.rb", input))
	p := parser.New(l)
	program := p.ParseAST()

	if len(p.Errors()) != 0 {
		for _, err := range p.Errors() {
			t.Errorf("parser_test error: %s\n", err)
		}
	}

	return l, program
}

func testArrayObject(t *testing.T, expected []any, actual object.EmeraldValue, rt *core.Runtime) error {
	array, ok := actual.Heap.(*core.ArrayInstance)
	if !ok {
		return fmt.Errorf("object not Array: type=%T value=(%+v) inspect=%s", actual, actual, actual.Inspect())
	}

	if len(array.Value) != len(expected) {
		return fmt.Errorf("wrong num of elements. want=%d, got=%d", len(expected), len(array.Value))
	}

	for i, expectedElem := range expected {
		testExpectedObject(t, expectedElem, array.Value[i], rt)
	}

	return nil
}

func testHashObject(t *testing.T, expected map[object.EmeraldValue]any, actual object.EmeraldValue, rt *core.Runtime) error {
	hash, ok := actual.Heap.(*core.HashInstance)
	if !ok {
		return fmt.Errorf("object is not Hash. got=%T (%+v)", actual, actual)
	}

	if hash.Values.Len() != len(expected) {
		return fmt.Errorf("hash has wrong number of Pairs. want=%d, got=%d", len(expected), hash.Values.Len())
	}

	for expectedKey, expectedValue := range expected {
		pair, ok := hash.Values.Get(expectedKey.HashKey())
		if !ok {
			return fmt.Errorf("no pair for given key in Pairs")
		}

		testExpectedObject(t, expectedValue, pair, rt)
	}

	return nil
}

func testIntegerObject(expected int64, actual object.EmeraldValue) error {
	if !actual.Is(object.INTEGER_VALUE) {
		return fmt.Errorf("object is not Integer. got=%s", actual.Inspect())
	}
	if int64(actual.Num) != expected {
		return fmt.Errorf("object has wrong value. got=%d, want=%d", int64(actual.Num), expected)
	}
	return nil
}

func testFloatObject(expected float64, actual object.EmeraldValue) error {
	if !actual.Is(object.FLOAT_VALUE) {
		return fmt.Errorf("object is not Float. got=%T (%+v)", actual, actual)
	}

	val := math.Float64frombits(actual.Num)

	if math.IsNaN(expected) {
		if !math.IsNaN(val) {
			return fmt.Errorf("object has wrong value. got=%f, want=NaN", val)
		}
		return nil
	}

	if math.IsNaN(val) || val < (expected-0.0001) || val > (expected+0.0001) {
		return fmt.Errorf("object has wrong value. got=%f, want=%f", val, expected)
	}
	return nil
}

func testBooleanObject(expected bool, actual object.EmeraldValue, rt *core.Runtime) error {
	if !actual.Is(object.TRUE_VALUE) && !actual.Is(object.FALSE_VALUE) {
		return fmt.Errorf("object is not Boolean. got=%s", actual.Inspect())
	}

	if actual.Is(object.TRUE_VALUE) != expected {
		return fmt.Errorf("object has wrong value. got=%t, want=%t", actual.Is(object.TRUE_VALUE), expected)
	}
	return nil
}

func testStringObject(expected string, actual object.EmeraldValue) error {
	result, ok := actual.Heap.(*core.StringInstance)
	if !ok {
		return fmt.Errorf("object is not String. got=%T (%+v)",
			actual, actual)
	}
	if result.Value != expected {
		return fmt.Errorf("object has wrong value. got=%q, want=%q",
			result.Value, expected)
	}
	return nil
}

func testSymbolObject(expected string, actual object.EmeraldValue) error {
	result, ok := actual.Heap.(*core.SymbolInstance)
	if !ok {
		return fmt.Errorf("object is not Symbol. got=%T (%+v)",
			actual, actual)
	}
	if result.Value != expected {
		return fmt.Errorf("object has wrong value. got=%q, want=%q",
			result.Value, expected)
	}
	return nil
}

func testClassObject(expected string, actual object.EmeraldValue, rt *core.Runtime) error {
	expectedClass := rt.Object.NamespaceDefinitionGet(expected)
	if expectedClass.IsNil() {
		return fmt.Errorf("undefined class %s", expected)
	}

	actualClass, ok := actual.Heap.(*object.Class)
	if !ok {
		return fmt.Errorf("expected class got=%s", actual.Inspect())
	}

	if expectedClass.Inspect() != actualClass.Name {
		return fmt.Errorf("expectedClass was expected to be %s, got=%s", expectedClass.Inspect(), actualClass.Name)
	}

	return nil
}

func testModuleObject(expected string, actual object.EmeraldValue, rt *core.Runtime) error {
	expectedModule := rt.Object.NamespaceDefinitionGet(expected)
	if expectedModule.IsNil() {
		return fmt.Errorf("undefined module %s", expected)
	}

	actualClass, ok := actual.Heap.(*object.Module)
	if !ok {
		return fmt.Errorf("expected module got=%s", actual.Inspect())
	}

	if expectedModule.Inspect() != actualClass.Name {
		return fmt.Errorf("expected module was expected to be %s, got=%s", expectedModule.Inspect(), actualClass.Name)
	}

	return nil
}

func testInstanceObject(expected string, actual object.EmeraldValue) error {
	var (
		class *object.Class
	)

	if expected == "Class" {
		class = actual.Heap.(*object.Class)
		expected = ""
	} else {
		if actual.Type() != object.INSTANCE_VALUE {
			return fmt.Errorf("expected instance got=%T", actual)
		}

		class = object.RealClass(actual).Heap.(*object.Class)
	}

	if class.Name != expected {
		return fmt.Errorf("expected instance to be instance of %s, but is instance of %s", expected, class.Name)
	}

	return nil
}

func splitErrorSpec(spec string) (string, string) {
	for i := 0; i < len(spec); i++ {
		if spec[i] != ':' {
			continue
		}
		if i+1 < len(spec) && spec[i+1] == ':' {
			i++
			continue
		}
		return spec[:i], spec[i+1:]
	}
	return spec, ""
}

func testErrorObject(expected string, actual object.EmeraldValue) error {
	className, msg := splitErrorSpec(expected)

	emeraldError, ok := actual.Heap.(object.EmeraldError)
	if !ok {
		return fmt.Errorf("object was not EmeraldError, got=%T", actual)
	}

	if emeraldError.ClassName() != className {
		return fmt.Errorf("unexpected error class \nwant=%s\ngot=%s", className, emeraldError.ClassName())
	}

	if emeraldError.Message() != msg {
		return fmt.Errorf("unexpected error msg \nwant=%s\ngot=%s", msg, emeraldError.Message())
	}

	return nil
}
