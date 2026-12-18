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
