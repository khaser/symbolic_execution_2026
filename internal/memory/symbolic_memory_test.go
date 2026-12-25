package memory

import (
	"testing"

	"symbolic-execution-course/internal/symbolic"
)

func assertInt(t *testing.T, value symbolic.SymbolicExpression, want int64) {
	t.Helper()
	got, ok := value.(*symbolic.IntConstant)
	if !ok || got.Value != want {
		t.Fatalf("got %v (%T), want %d", value, value, want)
	}
}

func TestAllocationAndAliasing(t *testing.T) {
	mem := NewSymbolicMemory()
	a := mem.Allocate(symbolic.StructType)
	b := mem.Allocate(symbolic.StructType)
	if a.ID == b.ID || a.ID == 0 || !a.Concrete {
		t.Fatal("allocations must have distinct nonzero concrete addresses")
	}
	a_alias := *a
	mem.AssignField(a, 0, symbolic.NewIntConstant(5))
	assertInt(t, mem.GetFieldValue(a, 1), 5)
	assertInt(t, mem.GetFieldValue(b, 0), 0)
	assertInt(t, mem.GetFieldValue(&a_alias, 0), 5)
	mem.AssignField(&a_alias, 0, symbolic.NewIntConstant(2))
	assertInt(t, mem.GetFieldValue(a, 0), 2)
	assertInt(t, mem.GetFieldValue(b, 0), 0)
	assertInt(t, mem.GetFieldValue(&a_alias, 0), 2)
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
