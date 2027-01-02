package memory

import (
	"testing"

	"github.com/ebukreev/go-z3/z3"
	"symbolic-execution-course/internal/symbolic"
	"symbolic-execution-course/internal/translator"
)

func assertInt(t *testing.T, value symbolic.SymbolicExpression, want int64) {
	t.Helper()
	got, ok := value.(*symbolic.IntConstant)
	if !ok || got.Value != want {
		t.Fatalf("got %v (%T), want %d", value, value, want)
	}
}

func TestTypedFields(t *testing.T) {
	mem := NewSymbolicMemory()
	p := mem.AllocateStruct([]symbolic.ExpressionType{symbolic.StringType, symbolic.IntType, symbolic.BoolType, symbolic.FloatType, symbolic.RefType})
	for index, want := range []string{"\"\"", "0", "false", "0", "nil"} {
		if got := mem.GetFieldValue(p, index).String(); got != want {
			t.Fatalf("zero field %d: got %s want %s", index, got, want)
		}
	}
	mem.AssignField(p, 0, symbolic.NewStringConstant("Alice"))
	mem.AssignField(p, 1, symbolic.NewIntConstant(25))
	mem.AssignField(p, 4, p)
	if mem.GetFieldValue(p, 0).String() != "\"Alice\"" || mem.GetFieldValue(p, 4) != p {
		t.Fatal("field assignment failed")
	}
}

func TestArrays(t *testing.T) {
	mem := NewSymbolicMemory()
	array := mem.AllocateArray(5, symbolic.IntType)
	for i := 0; i < 5; i++ {
		mem.AssignToArray(array, i, symbolic.NewIntConstant(int64(i*i)))
	}
	alias := *array
	mem.AssignToArray(&alias, 2, symbolic.NewIntConstant(99))
	for i, want := range []int64{0, 1, 99, 9, 16} {
		assertInt(t, mem.GetFromArray(array, i), want)
	}
	bools := mem.AllocateArray(2, symbolic.BoolType)
	if got := mem.GetFromArray(bools, 0).String(); got != "false" {
		t.Fatal(got)
	}
}

func checkSat(t *testing.T, mem *SymbolicMemory, constraints ...symbolic.SymbolicExpression) {
	t.Helper()
	tr := translator.NewZ3Translator()
	defer tr.Close()
	solver := z3.NewSolver(tr.GetContext().(*z3.Context))
	for _, constraint := range append(mem.ReferenceConstraints(), constraints...) {
		value, err := tr.TranslateExpression(constraint)
		if err != nil {
			t.Fatalf("translate %s: %v", constraint, err)
		}
		condition, ok := value.(z3.Bool)
		if !ok {
			t.Fatalf("expected SMT boolean, got %T", value)
		}
		solver.Assert(condition)
	}
	if sat, err := solver.Check(); err != nil || !sat {
		t.Fatalf("satisfiable=%v, error=%v", sat, err)
	}
}

func TestSymbolicStructAliasingSMT(t *testing.T) {
	mem := NewSymbolicMemory()
	layout := symbolic.NewStructType(symbolic.IntType)
	p := mem.NewSymbolicReference("foo1", layout)
	q := mem.NewSymbolicReference("foo2", layout)

	// setup
	mem.AssignField(q, 0, symbolic.NewIntConstant(5))
	before := mem.GetFieldValue(p, 0)
	mem.AssignField(p, 0, symbolic.NewIntConstant(2))
	after := mem.GetFieldValue(q, 0)

	// p = q |> before must be 5, after must be 2
	checkSat(t, &mem, symbolic.NewBinaryOperation(p, q, symbolic.EQ), symbolic.NewBinaryOperation(before, symbolic.NewIntConstant(5), symbolic.EQ))
	checkSat(t, &mem, symbolic.NewBinaryOperation(p, q, symbolic.EQ), symbolic.NewBinaryOperation(after, symbolic.NewIntConstant(2), symbolic.EQ))

	// p != q |> after must be 5
	checkSat(t, &mem, symbolic.NewBinaryOperation(p, q, symbolic.NE), symbolic.NewBinaryOperation(after, symbolic.NewIntConstant(5), symbolic.EQ))
}

func TestSymbolicArrayAliasingSMT(t *testing.T) {
	mem := NewSymbolicMemory()
	layout := symbolic.NewArrayType(2, symbolic.IntType)
	p := mem.NewSymbolicReference("a", layout)
	q := mem.NewSymbolicReference("b", layout)
	x := symbolic.NewSymbolicVariable("x", symbolic.IntType)

	// setup
	mem.AssignToArray(q, 0, x)
	mem.AssignToArray(p, 0, symbolic.NewIntConstant(7))
	mem.AssignToArray(p, 1, symbolic.NewIntConstant(9))
	read := mem.GetFromArray(q, 0)

	// p = q |> q[0] must be 7
	checkSat(t, &mem, symbolic.NewBinaryOperation(p, q, symbolic.EQ), symbolic.NewBinaryOperation(read, symbolic.NewIntConstant(7), symbolic.EQ))
	// p != q |> q[0] can be anything ("x")
	checkSat(t, &mem, symbolic.NewBinaryOperation(p, q, symbolic.NE), symbolic.NewBinaryOperation(read, symbolic.NewIntConstant(42), symbolic.EQ))
}

func TestTypedSlotCannotChangeType(t *testing.T) {
	mem := NewSymbolicMemory()
	p := mem.Allocate(symbolic.NewStructType(symbolic.IntType))
	mem.AssignField(p, 0, symbolic.NewIntConstant(1))
	defer func() {
		if recover() == nil {
			t.Fatal("changing the type of an existing slot must panic")
		}
	}()
	mem.AssignField(p, 0, symbolic.NewBoolConstant(true))
}
