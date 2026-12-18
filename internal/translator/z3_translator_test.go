package translator

import (
	"testing"

	"github.com/ebukreev/go-z3/z3"
	"symbolic-execution-course/internal/symbolic"
)

func translateBool(t *testing.T, tr *Z3Translator, expr symbolic.SymbolicExpression) z3.Bool {
	t.Helper()
	value, err := tr.TranslateExpression(expr)
	if err != nil {
		t.Fatalf("translation failed: %v", err)
	}
	b, ok := value.(z3.Bool)
	if !ok {
		t.Fatalf("expected z3.Bool, got %T", value)
	}
	return b
}

func TestTranslateBinaryAndLogicalOperations(t *testing.T) {
	tr := NewZ3Translator()
	defer tr.Close()

	x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
	y := symbolic.NewSymbolicVariable("y", symbolic.IntType)

	// x + y > 5
	sum := symbolic.NewBinaryOperation(x, y, symbolic.ADD)
	condition := symbolic.NewBinaryOperation(sum, symbolic.NewIntConstant(5), symbolic.GT)
	zb := translateBool(t, tr, condition)

	ctx := tr.GetContext().(*z3.Context)
	solver := z3.NewSolver(ctx)
	solver.Assert(zb)
	sat, err := solver.Check()
	if err != nil {
		t.Fatalf("solver error: %v", err)
	}
	if !sat {
		t.Fatal("expected x + y > 5 to be satisfiable")
	}

	// (x > 0) && (y < 10)
	andExpr := symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{
		symbolic.NewBinaryOperation(x, symbolic.NewIntConstant(0), symbolic.GT),
		symbolic.NewBinaryOperation(y, symbolic.NewIntConstant(10), symbolic.LT),
	}, symbolic.AND)
	andBool := translateBool(t, tr, andExpr)
	if _, err := tr.TranslateExpression(andExpr); err != nil {
		t.Fatalf("logical translation failed: %v", err)
	}

	solver2 := z3.NewSolver(ctx)
	solver2.Assert(andBool)
	sat, err = solver2.Check()
	if err != nil {
		t.Fatalf("solver error: %v", err)
	}
	if !sat {
		t.Fatal("expected conjunction to be satisfiable")
	}
}

func TestTranslateUnsatisfiableFormula(t *testing.T) {
	tr := NewZ3Translator()
	defer tr.Close()

	x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
	gt := symbolic.NewBinaryOperation(x, symbolic.NewIntConstant(5), symbolic.GT)
	lt := symbolic.NewBinaryOperation(x, symbolic.NewIntConstant(2), symbolic.LT)
	contradiction := symbolic.NewLogicalOperation(
		[]symbolic.SymbolicExpression{gt, lt},
		symbolic.AND,
	)

	zb := translateBool(t, tr, contradiction)
	ctx := tr.GetContext().(*z3.Context)
	solver := z3.NewSolver(ctx)
	solver.Assert(zb)
	sat, err := solver.Check()
	if err != nil {
		t.Fatalf("solver error: %v", err)
	}
	if sat {
		t.Fatal("expected x > 5 && x < 2 to be unsatisfiable")
	}
}

func TestTranslateFloatComparisonAndBitwise(t *testing.T) {
	tr := NewZ3Translator()
	defer tr.Close()

	f := symbolic.NewSymbolicVariable("f", symbolic.FloatType)
	floatCond := symbolic.NewBinaryOperation(f, symbolic.NewFloatConstant(1.5), symbolic.GT)
	value, err := tr.TranslateExpression(floatCond)
	if err != nil {
		t.Fatalf("float translation failed: %v", err)
	}
	if _, ok := value.(z3.Bool); !ok {
		t.Fatalf("expected z3.Bool for float comparison, got %T", value)
	}

	x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
	bitCond := symbolic.NewBinaryOperation(
		symbolic.NewBinaryOperation(x, symbolic.NewIntConstant(1), symbolic.BIT_AND),
		symbolic.NewIntConstant(1),
		symbolic.EQ,
	)
	bitValue, err := tr.TranslateExpression(bitCond)
	if err != nil {
		t.Fatalf("bitwise translation failed: %v", err)
	}
	if _, ok := bitValue.(z3.Bool); !ok {
		t.Fatalf("expected z3.Bool for bitwise comparison, got %T", bitValue)
	}
}

func TestTranslateUnsupportedExpressionReturnsError(t *testing.T) {
	tr := NewZ3Translator()
	defer tr.Close()

	if _, err := tr.TranslateExpression(nil); err == nil {
		t.Fatal("expected an error for nil expression")
	}
	if _, err := tr.TranslateExpression(symbolic.NewStringConstant("text")); err == nil {
		t.Fatal("expected an error for unsupported string constant")
	}
}
