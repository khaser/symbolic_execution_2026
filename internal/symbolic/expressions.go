// Package symbolic содержит конкретные реализации символьных выражений
package symbolic

import (
	"fmt"
	"strconv"
	"strings"
)

// SymbolicExpression - базовый интерфейс для всех символьных выражений
type SymbolicExpression interface {
	// Type возвращает тип выражения
	Type() ExpressionType

	// String возвращает строковое представление выражения
	String() string

	// Accept принимает visitor для обхода дерева выражений
	Accept(visitor Visitor) interface{}
}

// SymbolicVariable представляет символьную переменную
type SymbolicVariable struct {
	Name     string
	ExprType ExpressionType
}

// NewSymbolicVariable создаёт новую символьную переменную
func NewSymbolicVariable(name string, exprType ExpressionType) *SymbolicVariable {
	return &SymbolicVariable{
		Name:     name,
		ExprType: exprType,
	}
}

// Type возвращает тип переменной
func (sv *SymbolicVariable) Type() ExpressionType {
	return sv.ExprType
}

// String возвращает строковое представление переменной
func (sv *SymbolicVariable) String() string {
	return sv.Name
}

// Accept реализует Visitor pattern
func (sv *SymbolicVariable) Accept(visitor Visitor) interface{} {
	return visitor.VisitVariable(sv)
}

// IntConstant представляет целочисленную константу
type IntConstant struct {
	Value int64
}

// NewIntConstant создаёт новую целочисленную константу
func NewIntConstant(value int64) *IntConstant {
	return &IntConstant{Value: value}
}

// Type возвращает тип константы
func (ic *IntConstant) Type() ExpressionType {
	return IntType
}

// String возвращает строковое представление константы
func (ic *IntConstant) String() string {
	return fmt.Sprintf("%d", ic.Value)
}

// Accept реализует Visitor pattern
func (ic *IntConstant) Accept(visitor Visitor) interface{} {
	return visitor.VisitIntConstant(ic)
}

// BoolConstant представляет булеву константу
type BoolConstant struct {
	Value bool
}

// NewBoolConstant создаёт новую булеву константу
func NewBoolConstant(value bool) *BoolConstant {
	return &BoolConstant{Value: value}
}

// Type возвращает тип константы
func (bc *BoolConstant) Type() ExpressionType {
	return BoolType
}

// String возвращает строковое представление константы
func (bc *BoolConstant) String() string {
	return fmt.Sprintf("%t", bc.Value)
}

// Accept реализует Visitor pattern
func (bc *BoolConstant) Accept(visitor Visitor) interface{} {
	return visitor.VisitBoolConstant(bc)
}

type FloatConstant struct {
	Value float64
}

func NewFloatConstant(value float64) *FloatConstant {
	return &FloatConstant{Value: value}
}

func (fc *FloatConstant) Type() ExpressionType {
	return FloatType
}

func (fc *FloatConstant) String() string {
	return strconv.FormatFloat(fc.Value, 'g', -1, 64)
}

func (fc *FloatConstant) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitFloatConstant(*FloatConstant) interface{}
	}); ok {
		return v.VisitFloatConstant(fc)
	}
	return nil
}

type StringConstant struct {
	Value string
}

func NewStringConstant(value string) *StringConstant {
	return &StringConstant{Value: value}
}

func (sc *StringConstant) Type() ExpressionType {
	return StringType
}

func (sc *StringConstant) String() string {
	return strconv.Quote(sc.Value)
}

func (sc *StringConstant) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitStringConstant(*StringConstant) interface{}
	}); ok {
		return v.VisitStringConstant(sc)
	}
	return nil
}

type NilConstant struct{}

func NewNilConstant() *NilConstant {
	return &NilConstant{}
}

func (nc *NilConstant) Type() ExpressionType {
	return RefType
}

func (nc *NilConstant) String() string {
	return "nil"
}

func (nc *NilConstant) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitNilConstant(*NilConstant) interface{}
	}); ok {
		return v.VisitNilConstant(nc)
	}
	return nil
}

// BinaryOperation представляет бинарную операцию
type BinaryOperation struct {
	Left     SymbolicExpression
	Right    SymbolicExpression
	Operator BinaryOperator
}

// NewBinaryOperation создаёт новую бинарную операцию
func NewBinaryOperation(left, right SymbolicExpression, op BinaryOperator) *BinaryOperation {
	return &BinaryOperation{
		Left:     left,
		Right:    right,
		Operator: op,
	}
}

// Type возвращает результирующий тип операции
func (bo *BinaryOperation) Type() ExpressionType {
	switch bo.Operator {
	case EQ, NE, LT, LE, GT, GE:
		return BoolType
	case ADD:
		if bo.Left != nil && bo.Right != nil {
			switch {
			case bo.Left.Type() == FloatType || bo.Right.Type() == FloatType:
				if isNumeric(bo.Left.Type()) && isNumeric(bo.Right.Type()) {
					return FloatType
				}
			case bo.Left.Type() == StringType && bo.Right.Type() == StringType:
				return StringType
			case bo.Left.Type() == IntType && bo.Right.Type() == IntType:
				return IntType
			}
		}
		return UnknownType
	case SUB, MUL, DIV:
		if bo.Left != nil && bo.Right != nil && isNumeric(bo.Left.Type()) && isNumeric(bo.Right.Type()) {
			if bo.Left.Type() == FloatType || bo.Right.Type() == FloatType {
				return FloatType
			}
			return IntType
		}
		return UnknownType
	case MOD, BIT_AND, BIT_OR, BIT_XOR, BIT_CLEAR, SHL, SHR:
		if bo.Left != nil && bo.Right != nil && bo.Left.Type() == IntType && bo.Right.Type() == IntType {
			return IntType
		}
		return UnknownType
	default:
		return UnknownType
	}
}

func isNumeric(t ExpressionType) bool {
	return t == IntType || t == FloatType
}

// String возвращает строковое представление операции
func (bo *BinaryOperation) String() string {
	left := "<nil>"
	if bo.Left != nil {
		left = bo.Left.String()
	}
	right := "<nil>"
	if bo.Right != nil {
		right = bo.Right.String()
	}
	return fmt.Sprintf("(%s %s %s)", left, bo.Operator, right)
}

// Accept реализует Visitor pattern
func (bo *BinaryOperation) Accept(visitor Visitor) interface{} {
	return visitor.VisitBinaryOperation(bo)
}

// LogicalOperation представляет логическую операцию
type LogicalOperation struct {
	Operands []SymbolicExpression
	Operator LogicalOperator
}

// NewLogicalOperation создаёт новую логическую операцию
func NewLogicalOperation(operands []SymbolicExpression, op LogicalOperator) *LogicalOperation {
	copied := make([]SymbolicExpression, len(operands))
	copy(copied, operands)
	return &LogicalOperation{Operands: copied, Operator: op}
}

// Type возвращает тип логической операции (всегда bool)
func (lo *LogicalOperation) Type() ExpressionType {
	return BoolType
}

// String возвращает строковое представление логической операции
func (lo *LogicalOperation) String() string {
	switch lo.Operator {
	case NOT:
		if len(lo.Operands) == 0 {
			return "!"
		}
		return "!" + lo.Operands[0].String()
	case IMPLIES:
		if len(lo.Operands) < 2 {
			return "()"
		}
		return fmt.Sprintf("(%s => %s)", lo.Operands[0].String(), lo.Operands[1].String())
	default:
		parts := make([]string, len(lo.Operands))
		for i, operand := range lo.Operands {
			parts[i] = operand.String()
		}
		return fmt.Sprintf("(%s)", strings.Join(parts, fmt.Sprintf(" %s ", lo.Operator)))
	}
}

// Accept реализует Visitor pattern
func (lo *LogicalOperation) Accept(visitor Visitor) interface{} {
	return visitor.VisitLogicalOperation(lo)
}

// Операторы для бинарных выражений
type BinaryOperator int

const (
	// Арифметические операторы
	ADD BinaryOperator = iota
	SUB
	MUL
	DIV
	MOD

	// Операторы сравнения
	EQ // равно
	NE // не равно
	LT // меньше
	LE // меньше или равно
	GT // больше
	GE // больше или равно

	BIT_AND
	BIT_OR
	BIT_XOR
	BIT_CLEAR
	SHL
	SHR
)

// String возвращает строковое представление оператора
func (op BinaryOperator) String() string {
	switch op {
	case ADD:
		return "+"
	case SUB:
		return "-"
	case MUL:
		return "*"
	case DIV:
		return "/"
	case MOD:
		return "%"
	case EQ:
		return "=="
	case NE:
		return "!="
	case LT:
		return "<"
	case LE:
		return "<="
	case GT:
		return ">"
	case GE:
		return ">="
	case BIT_AND:
		return "&"
	case BIT_OR:
		return "|"
	case BIT_XOR:
		return "^"
	case BIT_CLEAR:
		return "&^"
	case SHL:
		return "<<"
	case SHR:
		return ">>"
	default:
		return "unknown"
	}
}

// Логические операторы
type LogicalOperator int

const (
	AND LogicalOperator = iota
	OR
	NOT
	IMPLIES
)

// String возвращает строковое представление логического оператора
func (op LogicalOperator) String() string {
	switch op {
	case AND:
		return "&&"
	case OR:
		return "||"
	case NOT:
		return "!"
	case IMPLIES:
		return "=>"
	default:
		return "unknown"
	}
}

type Ref struct {
	// TODO: Выбрать и написать внутреннее представление символьной ссылки
}

func (ref *Ref) Type() ExpressionType {
	panic("не реализовано")
}

func (ref *Ref) String() string {
	panic("не реализовано")
}

func (ref *Ref) Accept(visitor Visitor) interface{} {
	panic("не реализовано")
}

// TODO: Добавьте дополнительные типы выражений по необходимости:
// - UnaryOperation (унарные операции: -x, !x)
// - ArrayAccess (доступ к элементам массива: arr[index])
// - FunctionCall (вызовы функций: f(x, y))
// - ConditionalExpression (тернарный оператор: condition ? true_expr : false_expr)
