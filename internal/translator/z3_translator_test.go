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
