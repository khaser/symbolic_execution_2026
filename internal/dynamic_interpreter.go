package internal

import (
	"golang.org/x/tools/go/ssa"
	"go/types"
	"go/constant"
	"symbolic-execution-course/internal/memory"
	"symbolic-execution-course/internal/symbolic"
)

type Interpreter struct {
	CallStack     []CallStackFrame
	Analyser      *Analyser
	PathCondition symbolic.SymbolicExpression
	Heap          memory.Memory
	Values        map[ssa.Value]symbolic.SymbolicExpression
	Finished      bool
	Steps         int
}

type CallStackFrame struct {
	Function    *ssa.Function
	LocalMemory map[string]symbolic.SymbolicExpression
	ReturnValue symbolic.SymbolicExpression
}

func (interpreter *Interpreter) interpretDynamically(element ssa.Instruction) []Interpreter {
	switch element.(type) {
	// TODO implement me
	}
	panic("implement me")
}

func (interpreter *Interpreter) resolveExpression(value ssa.Value) symbolic.SymbolicExpression {
	switch typed := value.(type) {
	case *ssa.Const:
		return resolveConst(typed)
	case *ssa.Parameter:
		expr := symbolic.NewSymbolicVariable(typed.Name(), expressionTypeOf(typed.Type()))
		return expr
	case *ssa.Function:
		return symbolic.NewStringConstant(typed.Name())
	case *ssa.Builtin:
		return symbolic.NewStringConstant(typed.Name())
	case *ssa.Global:
		return symbolic.NewSymbolicVariable(typed.Name(), symbolic.RefType)
	}

	return symbolic.NewSymbolicVariable(value.Name(), expressionTypeOf(value.Type()))
}

func resolveConst(c *ssa.Const) symbolic.SymbolicExpression {
	if c == nil {
		return symbolic.NewNilConstant()
	}
	if c.Value == nil {
		switch {
		case isBasicKind(c.Type(), types.String):
			return symbolic.NewStringConstant("")
		case isBasicKind(c.Type(), types.Bool):
			return symbolic.NewBoolConstant(false)
		case isBasicKind(c.Type(), types.Int), isBasicKind(c.Type(), types.Int64):
			return symbolic.NewIntConstant(0)
		case isFloatType(c.Type()):
			return symbolic.NewFloatConstant(0)
		default:
			return symbolic.NewNilConstant()
		}
	}

	switch c.Value.Kind() {
	case constant.Int:
		if value, ok := constant.Int64Val(c.Value); ok {
			return symbolic.NewIntConstant(value)
		}
		return symbolic.NewIntConstant(0)
	case constant.Float:
		if value, ok := constant.Float64Val(c.Value); ok {
			return symbolic.NewFloatConstant(value)
		}
		return symbolic.NewFloatConstant(0)
	case constant.Bool:
		return symbolic.NewBoolConstant(constant.BoolVal(c.Value))
	case constant.String:
		return symbolic.NewStringConstant(constant.StringVal(c.Value))
	case constant.Complex:
		return symbolic.NewSymbolicVariable(c.Name(), symbolic.FloatType)
	default:
		return symbolic.NewSymbolicVariable(c.Name(), expressionTypeOf(c.Type()))
	}
}

func isBasicKind(tpe types.Type, kind types.BasicKind) bool {
	basic, ok := tpe.Underlying().(*types.Basic)
	return ok && basic.Kind() == kind
}

func isFloatType(tpe types.Type) bool {
	basic, ok := tpe.Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsFloat != 0
}

func (interpreter *Interpreter) currentInstruction() ssa.Instruction {
	return nil;
}

func expressionTypeOf(tpe types.Type) symbolic.ExpressionType {
	switch typed := tpe.(type) {
	case *types.Named:
		return expressionTypeOf(typed.Underlying())
	case *types.Alias:
		return expressionTypeOf(typed.Underlying())
	case *types.Pointer:
		return symbolic.RefType
	case *types.Slice, *types.Array:
		return symbolic.ArrayType
	case *types.Struct:
		return symbolic.StructType
	case *types.Interface:
		return symbolic.UnknownType
	case *types.Basic:
		switch {
		case typed.Info()&types.IsBoolean != 0:
			return symbolic.BoolType
		case typed.Info()&types.IsString != 0:
			return symbolic.StringType
		case typed.Info()&types.IsFloat != 0:
			return symbolic.FloatType
		case typed.Info()&types.IsInteger != 0:
			return symbolic.IntType
		default:
			return symbolic.UnknownType
		}
	}
	return symbolic.UnknownType
}
