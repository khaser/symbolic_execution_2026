package symbolic

import "testing"

func TestBinaryOperationTypesAndString(t *testing.T) {
	x := NewSymbolicVariable("x", IntType)
	y := NewSymbolicVariable("y", IntType)

	sum := NewBinaryOperation(x, y, ADD)
	if sum.Type() != IntType {
		t.Fatalf("expected int type, got %s", sum.Type())
	}
	if got := sum.String(); got != "(x + y)" {
		t.Fatalf("unexpected string: %s", got)
	}

	condition := NewBinaryOperation(sum, NewIntConstant(5), GT)
	if condition.Type() != BoolType {
		t.Fatalf("expected bool type, got %s", condition.Type())
	}
	if got := condition.String(); got != "((x + y) > 5)" {
		t.Fatalf("unexpected string: %s", got)
	}

	f := NewSymbolicVariable("f", FloatType)
	product := NewBinaryOperation(f, NewIntConstant(2), MUL)
	if product.Type() != FloatType {
		t.Fatalf("expected float type, got %s", product.Type())
	}
}

func TestLogicalOperationAndString(t *testing.T) {
	a := NewSymbolicVariable("a", BoolType)
	b := NewSymbolicVariable("b", BoolType)

	andExpr := NewLogicalOperation([]SymbolicExpression{a, b}, AND)
	if andExpr.Type() != BoolType {
		t.Fatalf("expected bool type, got %s", andExpr.Type())
	}
	if got := andExpr.String(); got != "(a && b)" {
		t.Fatalf("unexpected string: %s", got)
	}

	notExpr := NewLogicalOperation([]SymbolicExpression{a}, NOT)
	if got := notExpr.String(); got != "!a" {
		t.Fatalf("unexpected string: %s", got)
	}

	implExpr := NewLogicalOperation([]SymbolicExpression{a, b}, IMPLIES)
	if got := implExpr.String(); got != "(a => b)" {
		t.Fatalf("unexpected string: %s", got)
	}
}
