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

// InitialMemoryRead describes a slot before any allocation or explicit writes.
type InitialMemoryRead struct {
	MemoryID uint64
	Address  Ref
	Index    int
	ExprType ExpressionType
}

func (r *InitialMemoryRead) Type() ExpressionType { return r.ExprType }

func (r *InitialMemoryRead) String() string {
	return fmt.Sprintf("initial_%d_%s(%s, %d)", r.MemoryID, r.ExprType, r.Address.String(), r.Index)
}

func (r *InitialMemoryRead) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitInitialMemoryRead(*InitialMemoryRead) interface{}
	}); ok {
		return v.VisitInitialMemoryRead(r)
	}
	return nil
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

type UnaryOperator int

const (
	UNARY_NEG UnaryOperator = iota
	UNARY_NOT
	UNARY_BIT_NOT
)

func (op UnaryOperator) String() string {
	switch op {
	case UNARY_NEG:
		return "-"
	case UNARY_NOT:
		return "!"
	case UNARY_BIT_NOT:
		return "~"
	default:
		return "?"
	}
}

type UnaryOperation struct {
	Operand  SymbolicExpression
	Operator UnaryOperator
}

func NewUnaryOperation(operand SymbolicExpression, op UnaryOperator) *UnaryOperation {
	return &UnaryOperation{Operand: operand, Operator: op}
}

func (uo *UnaryOperation) Type() ExpressionType {
	if uo.Operator == UNARY_NOT {
		return BoolType
	}
	if uo.Operand != nil {
		return uo.Operand.Type()
	}
	return UnknownType
}

func (uo *UnaryOperation) String() string {
	operand := "<nil>"
	if uo.Operand != nil {
		operand = uo.Operand.String()
	}
	return fmt.Sprintf("%s%s", uo.Operator, operand)
}

func (uo *UnaryOperation) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitUnaryOperation(*UnaryOperation) interface{}
	}); ok {
		return v.VisitUnaryOperation(uo)
	}
	return nil
}

type ConvertOperation struct {
	Operand    SymbolicExpression
	TargetType ExpressionType
}

func NewConvertOperation(operand SymbolicExpression, targetType ExpressionType) *ConvertOperation {
	return &ConvertOperation{Operand: operand, TargetType: targetType}
}

func (co *ConvertOperation) Type() ExpressionType {
	return co.TargetType
}

func (co *ConvertOperation) String() string {
	operand := "<nil>"
	if co.Operand != nil {
		operand = co.Operand.String()
	}
	return fmt.Sprintf("%s(%s)", co.TargetType, operand)
}

func (co *ConvertOperation) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitConvertOperation(*ConvertOperation) interface{}
	}); ok {
		return v.VisitConvertOperation(co)
	}
	return nil
}

type ArrayAccess struct {
	Array       SymbolicExpression
	Index       SymbolicExpression
	ElementType ExpressionType
}

func NewArrayAccess(array, index SymbolicExpression) *ArrayAccess {
	return &ArrayAccess{Array: array, Index: index, ElementType: UnknownType}
}

func NewTypedArrayAccess(array, index SymbolicExpression, elemType ExpressionType) *ArrayAccess {
	return &ArrayAccess{Array: array, Index: index, ElementType: elemType}
}

func (aa *ArrayAccess) Type() ExpressionType {
	return aa.ElementType
}

func (aa *ArrayAccess) String() string {
	array := "<nil>"
	if aa.Array != nil {
		array = aa.Array.String()
	}
	index := "<nil>"
	if aa.Index != nil {
		index = aa.Index.String()
	}
	return fmt.Sprintf("%s[%s]", array, index)
}

func (aa *ArrayAccess) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitArrayAccess(*ArrayAccess) interface{}
	}); ok {
		return v.VisitArrayAccess(aa)
	}
	return nil
}

type ArrayUpdate struct {
	Array       SymbolicExpression
	Index       SymbolicExpression
	Value       SymbolicExpression
	ElementType ExpressionType
}

func NewArrayUpdate(array, index, value SymbolicExpression) *ArrayUpdate {
	return &ArrayUpdate{Array: array, Index: index, Value: value, ElementType: UnknownType}
}

func NewTypedArrayUpdate(array, index, value SymbolicExpression, elemType ExpressionType) *ArrayUpdate {
	return &ArrayUpdate{Array: array, Index: index, Value: value, ElementType: elemType}
}

func (au *ArrayUpdate) Type() ExpressionType {
	return ArrayType
}

func (au *ArrayUpdate) String() string {
	array := "<nil>"
	if au.Array != nil {
		array = au.Array.String()
	}
	index := "<nil>"
	if au.Index != nil {
		index = au.Index.String()
	}
	value := "<nil>"
	if au.Value != nil {
		value = au.Value.String()
	}
	return fmt.Sprintf("store(%s, %s, %s)", array, index, value)
}

func (au *ArrayUpdate) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitArrayUpdate(*ArrayUpdate) interface{}
	}); ok {
		return v.VisitArrayUpdate(au)
	}
	return nil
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
	ID int
	Concrete   bool
	Name       string
	TargetType ExpressionType
	Layout     *ObjectType
	IsNull     bool
}

func (ref *Ref) Type() ExpressionType {
	return RefType
}

func (ref *Ref) String() string {
	if ref == nil || ref.IsNull {
		return "nil"
	}
	name := ref.Name
	if name == "" {
		name = fmt.Sprintf("ref_%d", ref.ID)
	}
	return name
}

func (ref *Ref) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitRef(*Ref) interface{}
	}); ok {
		return v.VisitRef(ref)
	}
	return ref.String()
}

// TODO: Добавьте дополнительные типы выражений по необходимости:
// - FunctionCall (вызовы функций: f(x, y))
// - ConditionalExpression (тернарный оператор: condition ? true_expr : false_expr)
