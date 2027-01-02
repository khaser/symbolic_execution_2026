package memory

import (
	"testing"

	"github.com/ebukreev/go-z3/z3"
	"symbolic-execution-course/internal/symbolic"
	"symbolic-execution-course/internal/translator"
)

func checkUnsat(t *testing.T, constraints ...symbolic.SymbolicExpression) {
	t.Helper()
	tr := translator.NewZ3Translator()
	defer tr.Close()
	solver := z3.NewSolver(tr.GetContext().(*z3.Context))
	for _, constraint := range constraints {
		value, err := tr.TranslateExpression(constraint)
		if err != nil {
			t.Fatal(err)
		}
		solver.Assert(value.(z3.Bool))
	}
	if sat, err := solver.Check(); err != nil || sat {
		t.Fatalf("expected unsatisfiable, got sat=%v, error=%v", sat, err)
	}
}

func TestAllocationInitializesSymbolicAlias(t *testing.T) {
	mem := NewSymbolicMemory()
	layout := symbolic.NewArrayType(1, symbolic.IntType)
	p := mem.NewSymbolicReference("p", layout)
	before := mem.GetFromArray(p, 0)
	a := mem.Allocate(layout)
	checkUnsat(t,
		symbolic.NewBinaryOperation(p, a, symbolic.EQ),
		symbolic.NewBinaryOperation(mem.GetFromArray(p, 0), symbolic.NewIntConstant(0), symbolic.NE))
	checkSat(t, &mem, symbolic.NewBinaryOperation(mem.GetFromArray(a, 0), symbolic.NewIntConstant(0), symbolic.EQ))

	mem.AssignToArray(a, 0, symbolic.NewIntConstant(7))
	checkUnsat(t,
		symbolic.NewBinaryOperation(p, a, symbolic.EQ),
		symbolic.NewBinaryOperation(mem.GetFromArray(p, 0), symbolic.NewIntConstant(7), symbolic.NE))
	checkSat(t, &mem, symbolic.NewBinaryOperation(mem.GetFromArray(p, 0), symbolic.NewIntConstant(7), symbolic.NE))
	// Later allocation and writes must not change an earlier read expression.
	checkSat(t, &mem, symbolic.NewBinaryOperation(before, symbolic.NewIntConstant(42), symbolic.EQ))
}

func TestInitialContentsAcrossClone(t *testing.T) {
	mem := NewSymbolicMemory()
	layout := symbolic.NewStructType(symbolic.IntType)
	p := mem.NewSymbolicReference("p", layout)
	branch := mem.Clone()
	before := mem.GetFieldValue(p, 0)
	checkUnsat(t, symbolic.NewBinaryOperation(before, branch.GetFieldValue(p, 0), symbolic.NE))
	branch.AssignField(p, 0, symbolic.NewIntConstant(7))
	assertInt(t, branch.GetFieldValue(p, 0), 7)
	checkSat(t, &mem, symbolic.NewBinaryOperation(mem.GetFieldValue(p, 0), symbolic.NewIntConstant(42), symbolic.EQ))

	other := NewSymbolicMemory()
	q := other.NewSymbolicReference("p", layout)
	checkSat(t, &mem, symbolic.NewBinaryOperation(before, other.GetFieldValue(q, 0), symbolic.NE))
}
