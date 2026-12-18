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
	ctx    *z3.Context
	config *z3.Config
	vars   map[string]z3.Value // Кэш переменных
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
	// TODO: Реализовать
	// 1. Транслировать левый и правый операнды
	// 2. В зависимости от оператора создать соответствующую Z3 операцию

	// Подсказки по операциям в Z3:
	// - Арифметические: left.Add(right), left.Sub(right), left.Mul(right), left.Div(right)
	// - Сравнения: left.Eq(right), left.LT(right), left.LE(right), etc.
	// - Приводите типы: left.(z3.Int), right.(z3.Int) для int операций

	panic("не реализовано")
}

// VisitLogicalOperation транслирует логическую операцию в Z3
func (zt *Z3Translator) VisitLogicalOperation(expr *symbolic.LogicalOperation) interface{} {
	// TODO: Реализовать
	// 1. Транслировать все операнды
	// 2. Применить соответствующую логическую операцию

	// Подсказки:
	// - AND: zt.ctx.And(operands...)
	// - OR: zt.ctx.Or(operands...)
	// - NOT: operand.Not() (для единственного операнда)
	// - IMPLIES: antecedent.Implies(consequent)

	panic("не реализовано")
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
