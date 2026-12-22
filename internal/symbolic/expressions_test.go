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

func TestUnaryAndConversionExpressions(t *testing.T) {
	x := NewSymbolicVariable("x", IntType)
	neg := NewUnaryOperation(x, UNARY_NEG)
	if neg.Type() != IntType || neg.String() != "-x" {
		t.Fatalf("unexpected unary expression: %s (%s)", neg.String(), neg.Type())
	}

	conv := NewConvertOperation(x, FloatType)
	if conv.Type() != FloatType {
		t.Fatalf("expected float type, got %s", conv.Type())
	}
}

func TestArrayExpressions(t *testing.T) {
	array := NewSymbolicVariable("arr", ArrayType)
	index := NewIntConstant(2)
	value := NewIntConstant(42)

	read := NewTypedArrayAccess(array, index, IntType)
	if read.Type() != IntType {
		t.Fatalf("expected int type, got %s", read.Type())
	}
	if got := read.String(); got != "arr[2]" {
		t.Fatalf("unexpected string: %s", got)
	}

	update := NewTypedArrayUpdate(array, index, value, IntType)
	if update.Type() != ArrayType {
		t.Fatalf("expected array type, got %s", update.Type())
	}
}
