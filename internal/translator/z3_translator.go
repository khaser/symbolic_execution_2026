// Package translator содержит реализацию транслятора в Z3
package translator

import (
	"fmt"
	"math/big"

	"github.com/ebukreev/go-z3/z3"
	"symbolic-execution-course/internal/symbolic"
)

// Z3Translator транслирует символьные выражения в Z3 формулы
type Z3Translator struct {
	ctx                    *z3.Context
	config                 *z3.Config
	vars                   map[string]z3.Value // Кэш переменных
	initialMemoryFunctions map[initialMemoryKey]z3.FuncDecl
}

type initialMemoryKey struct {
	memoryID uint64
	exprType symbolic.ExpressionType
}

func (zt *Z3Translator) VisitInitialMemoryRead(expr *symbolic.InitialMemoryRead) interface{} {
	key := initialMemoryKey{expr.MemoryID, expr.ExprType}
	function, ok := zt.initialMemoryFunctions[key]
	if !ok {
		var resultSort z3.Sort
		switch expr.ExprType {
		case symbolic.IntType, symbolic.RefType:
			resultSort = zt.ctx.IntSort()
		case symbolic.BoolType:
			resultSort = zt.ctx.BoolSort()
		case symbolic.FloatType:
			resultSort = zt.ctx.RealSort()
		default:
			return nil
		}
		if zt.initialMemoryFunctions == nil {
			zt.initialMemoryFunctions = make(map[initialMemoryKey]z3.FuncDecl)
		}
		function = zt.ctx.FreshFuncDecl(fmt.Sprintf("initial_%d_%s", expr.MemoryID, expr.ExprType),
			[]z3.Sort{zt.ctx.IntSort(), zt.ctx.IntSort()}, resultSort)
		zt.initialMemoryFunctions[key] = function
	}
	address := zt.VisitRef(&expr.Address).(z3.Value)
	index := zt.ctx.FromInt(int64(expr.Index), zt.ctx.IntSort())
	return function.Apply(address, index)
}

// NewZ3Translator создаёт новый экземпляр Z3 транслятора
func NewZ3Translator() *Z3Translator {
	config := &z3.Config{}
	ctx := z3.NewContext(config)

	return &Z3Translator{
		ctx:    ctx,
		config: config,
		vars:   make(map[string]z3.Value),
	}
}

// GetContext возвращает Z3 контекст
func (zt *Z3Translator) GetContext() interface{} {
	return zt.ctx
}

// Reset сбрасывает состояние транслятора
func (zt *Z3Translator) Reset() {
	zt.vars = make(map[string]z3.Value)
}

// Close освобождает ресурсы
func (zt *Z3Translator) Close() {
	// Z3 контекст закрывается автоматически
}

// TranslateExpression транслирует символьное выражение в Z3
func (zt *Z3Translator) TranslateExpression(expr symbolic.SymbolicExpression) (interface{}, error) {
	if expr == nil {
		return nil, NewTranslationError("nil expression", nil)
	}
	result := expr.Accept(zt)
	if result == nil {
		return nil, NewTranslationError(fmt.Sprintf("unsupported expression: %s", expr.String()), expr)
	}
	return result, nil
}

// VisitVariable транслирует символьную переменную в Z3
func (zt *Z3Translator) VisitVariable(expr *symbolic.SymbolicVariable) interface{} {
	if v, exists := zt.vars[expr.Name]; exists {
		return v
	}

	v := zt.createZ3Variable(expr.Name, expr.ExprType)
	if v != nil {
		zt.vars[expr.Name] = v
	}
	return v
}

// VisitIntConstant транслирует целочисленную константу в Z3
func (zt *Z3Translator) VisitIntConstant(expr *symbolic.IntConstant) interface{} {
	return zt.ctx.FromInt(expr.Value, zt.ctx.IntSort())
}

// VisitBoolConstant транслирует булеву константу в Z3
func (zt *Z3Translator) VisitBoolConstant(expr *symbolic.BoolConstant) interface{} {
	return zt.ctx.FromBool(expr.Value)
}

// VisitFloatConstant translates a floating-point constant into Z3.
func (zt *Z3Translator) VisitFloatConstant(expr *symbolic.FloatConstant) interface{} {
	rat := new(big.Rat).SetFloat64(expr.Value)
	if rat == nil {
		return nil
	}
	return zt.ctx.FromBigRat(rat)
}

// VisitUnaryOperation translates a unary operation into Z3.
func (zt *Z3Translator) VisitUnaryOperation(expr *symbolic.UnaryOperation) interface{} {
	if expr.Operand == nil {
		return nil
	}
	operand := expr.Operand.Accept(zt)
	switch expr.Operator {
	case symbolic.UNARY_NEG:
		if v, ok := operand.(z3.Int); ok {
			return v.Neg()
		}
		if v, ok := operand.(z3.Real); ok {
			return v.Neg()
		}
	case symbolic.UNARY_NOT:
		if v, ok := operand.(z3.Bool); ok {
			return v.Not()
		}
	case symbolic.UNARY_BIT_NOT:
		if v, ok := operand.(z3.Int); ok {
			one := zt.ctx.FromInt(1, zt.ctx.IntSort()).(z3.Int)
			return v.Neg().Sub(one)
		}
	}
	return nil
}

// VisitConvertOperation translates a type conversion into Z3.
func (zt *Z3Translator) VisitConvertOperation(expr *symbolic.ConvertOperation) interface{} {
	if expr.Operand == nil {
		return nil
	}
	operand := expr.Operand.Accept(zt)
	if operand == nil {
		return nil
	}
	if expr.Operand.Type() == expr.TargetType {
		return operand
	}
	switch expr.TargetType {
	case symbolic.FloatType:
		if v, ok := operand.(z3.Int); ok {
			return v.ToReal()
		}
		if v, ok := operand.(z3.Real); ok {
			return v
		}
	case symbolic.IntType:
		if v, ok := operand.(z3.Real); ok {
			return v.ToInt()
		}
		if v, ok := operand.(z3.Int); ok {
			return v
		}
	case symbolic.BoolType:
		if v, ok := operand.(z3.Bool); ok {
			return v
		}
	default:
		return operand
	}
	return nil
}

// VisitBinaryOperation транслирует бинарную операцию в Z3
func (zt *Z3Translator) VisitBinaryOperation(expr *symbolic.BinaryOperation) interface{} {
	if expr.Left == nil || expr.Right == nil {
		return nil
	}
	left := expr.Left.Accept(zt)
	right := expr.Right.Accept(zt)
	if left == nil || right == nil {
		return nil
	}

	useFloat := expr.Type() == symbolic.FloatType ||
		expr.Left.Type() == symbolic.FloatType || expr.Right.Type() == symbolic.FloatType

	switch expr.Operator {
	case symbolic.ADD, symbolic.SUB, symbolic.MUL, symbolic.DIV, symbolic.MOD:
		if useFloat && expr.Operator != symbolic.MOD {
			l, lok := toReal(left)
			r, rok := toReal(right)
			if !lok || !rok {
				return nil
			}
			switch expr.Operator {
			case symbolic.ADD:
				return l.Add(r)
			case symbolic.SUB:
				return l.Sub(r)
			case symbolic.MUL:
				return l.Mul(r)
			case symbolic.DIV:
				return l.Div(r)
			}
		}
		l, lok := toInt(left)
		r, rok := toInt(right)
		if !lok || !rok {
			return nil
		}
		switch expr.Operator {
		case symbolic.ADD:
			return l.Add(r)
		case symbolic.SUB:
			return l.Sub(r)
		case symbolic.MUL:
			return l.Mul(r)
		case symbolic.DIV:
			return l.Div(r)
		case symbolic.MOD:
			return l.Rem(r)
		}
	case symbolic.EQ, symbolic.NE:
		if lb, ok := left.(z3.Bool); ok {
			if rb, ok := right.(z3.Bool); ok {
				if expr.Operator == symbolic.EQ {
					return lb.Eq(rb)
				}
				return lb.NE(rb)
			}
			return nil
		}
		if useFloat {
			l, lok := toReal(left)
			r, rok := toReal(right)
			if !lok || !rok {
				return nil
			}
			if expr.Operator == symbolic.EQ {
				return l.Eq(r)
			}
			return l.NE(r)
		}
		l, lok := toInt(left)
		r, rok := toInt(right)
		if !lok || !rok {
			return nil
		}
		if expr.Operator == symbolic.EQ {
			return l.Eq(r)
		}
		return l.NE(r)
	case symbolic.LT, symbolic.LE, symbolic.GT, symbolic.GE:
		if useFloat {
			l, lok := toReal(left)
			r, rok := toReal(right)
			if !lok || !rok {
				return nil
			}
			switch expr.Operator {
			case symbolic.LT:
				return l.LT(r)
			case symbolic.LE:
				return l.LE(r)
			case symbolic.GT:
				return l.GT(r)
			case symbolic.GE:
				return l.GE(r)
			}
		}
		l, lok := toInt(left)
		r, rok := toInt(right)
		if !lok || !rok {
			return nil
		}
		switch expr.Operator {
		case symbolic.LT:
			return l.LT(r)
		case symbolic.LE:
			return l.LE(r)
		case symbolic.GT:
			return l.GT(r)
		case symbolic.GE:
			return l.GE(r)
		}
	case symbolic.BIT_AND, symbolic.BIT_OR, symbolic.BIT_XOR, symbolic.BIT_CLEAR, symbolic.SHL, symbolic.SHR:
		l, lok := toInt(left)
		r, rok := toInt(right)
		if !lok || !rok {
			return nil
		}
		lb := l.ToBV(64)
		rb := r.ToBV(64)
		switch expr.Operator {
		case symbolic.BIT_AND:
			return lb.And(rb).SToInt()
		case symbolic.BIT_OR:
			return lb.Or(rb).SToInt()
		case symbolic.BIT_XOR:
			return lb.Xor(rb).SToInt()
		case symbolic.BIT_CLEAR:
			return lb.And(rb.Not()).SToInt()
		case symbolic.SHL:
			return lb.Lsh(rb).SToInt()
		case symbolic.SHR:
			return lb.SRsh(rb).SToInt()
		}
	}
	return nil
}

// VisitLogicalOperation транслирует логическую операцию в Z3
func (zt *Z3Translator) VisitLogicalOperation(expr *symbolic.LogicalOperation) interface{} {
	operands := make([]z3.Bool, len(expr.Operands))
	for i, operand := range expr.Operands {
		if operand == nil {
			return nil
		}
		value := operand.Accept(zt)
		b, ok := value.(z3.Bool)
		if !ok {
			return nil
		}
		operands[i] = b
	}

	switch expr.Operator {
	case symbolic.AND:
		if len(operands) == 0 {
			return zt.ctx.FromBool(true)
		}
		return operands[0].And(operands[1:]...)
	case symbolic.OR:
		if len(operands) == 0 {
			return zt.ctx.FromBool(false)
		}
		return operands[0].Or(operands[1:]...)
	case symbolic.NOT:
		if len(operands) != 1 {
			return nil
		}
		return operands[0].Not()
	case symbolic.IMPLIES:
		if len(operands) < 2 {
			return nil
		}
		return operands[0].Implies(operands[1])
	default:
		return nil
	}
}

// VisitArrayAccess translates an array read into Z3.
func (zt *Z3Translator) VisitArrayAccess(expr *symbolic.ArrayAccess) interface{} {
	if expr.Array == nil || expr.Index == nil {
		return nil
	}
	arrayVal := expr.Array.Accept(zt)
	array, ok := arrayVal.(z3.Array)
	if !ok {
		return nil
	}
	indexVal := expr.Index.Accept(zt)
	index, ok := toInt(indexVal)
	if !ok {
		return nil
	}
	return array.Select(index)
}

// VisitArrayUpdate translates an array write into Z3.
func (zt *Z3Translator) VisitArrayUpdate(expr *symbolic.ArrayUpdate) interface{} {
	if expr.Array == nil || expr.Index == nil || expr.Value == nil {
		return nil
	}
	arrayVal := expr.Array.Accept(zt)
	array, ok := arrayVal.(z3.Array)
	if !ok {
		return nil
	}
	indexVal := expr.Index.Accept(zt)
	index, ok := toInt(indexVal)
	if !ok {
		return nil
	}
	valueVal := expr.Value.Accept(zt)
	if valueVal == nil {
		return nil
	}
	var stored z3.Value
	if expr.ElementType != symbolic.UnknownType {
		v, err := zt.castToZ3Type(valueVal, expr.ElementType)
		if err != nil {
			return nil
		}
		stored = v
	} else {
		v, ok := valueVal.(z3.Value)
		if !ok {
			return nil
		}
		stored = v
	}
	return array.Store(index, stored)
}

// VisitRef translates a reference into a Z3 integer address.
func (zt *Z3Translator) VisitRef(expr *symbolic.Ref) interface{} {
	if expr == nil || expr.IsNull {
		return zt.ctx.FromInt(0, zt.ctx.IntSort())
	}
	if expr.Concrete {
		return zt.ctx.FromInt(int64(expr.ID), zt.ctx.IntSort())
	}
	name := expr.String()
	if v, exists := zt.vars[name]; exists {
		return v
	}
	v := zt.ctx.IntConst(name)
	zt.vars[name] = v
	return v
}

// Вспомогательные методы

// createZ3Variable создаёт Z3 переменную соответствующего типа
func (zt *Z3Translator) createZ3Variable(name string, exprType symbolic.ExpressionType) z3.Value {
	switch exprType {
	case symbolic.IntType:
		return zt.ctx.IntConst(name)
	case symbolic.BoolType:
		return zt.ctx.BoolConst(name)
	case symbolic.FloatType:
		return zt.ctx.RealConst(name)
	case symbolic.ArrayType:
		return zt.ctx.Const(name, zt.ctx.ArraySort(zt.ctx.IntSort(), zt.ctx.IntSort()))
	case symbolic.RefType:
		return zt.ctx.IntConst(name)
	default:
		return nil
	}
}

// castToZ3Type приводит значение к нужному Z3 типу
func (zt *Z3Translator) castToZ3Type(value interface{}, targetType symbolic.ExpressionType) (z3.Value, error) {
	if value == nil {
		return nil, fmt.Errorf("cannot cast nil value")
	}
	switch targetType {
	case symbolic.IntType:
		switch v := value.(type) {
		case z3.Int:
			return v, nil
		case z3.BV:
			return v.SToInt(), nil
		case z3.Real:
			return v.ToInt(), nil
		}
	case symbolic.BoolType:
		if v, ok := value.(z3.Bool); ok {
			return v, nil
		}
	case symbolic.FloatType:
		switch v := value.(type) {
		case z3.Real:
			return v, nil
		case z3.Int:
			return v.ToReal(), nil
		}
	case symbolic.ArrayType:
		if v, ok := value.(z3.Array); ok {
			return v, nil
		}
	}
	return nil, NewTranslationError(fmt.Sprintf("cannot cast %T to %s", value, targetType), nil)
}

func toInt(value interface{}) (z3.Int, bool) {
	switch v := value.(type) {
	case z3.Int:
		return v, true
	case z3.BV:
		return v.SToInt(), true
	case z3.Real:
		return v.ToInt(), true
	default:
		return z3.Int{}, false
	}
}

func toReal(value interface{}) (z3.Real, bool) {
	switch v := value.(type) {
	case z3.Real:
		return v, true
	case z3.Int:
		return v.ToReal(), true
	default:
		return z3.Real{}, false
	}
}
