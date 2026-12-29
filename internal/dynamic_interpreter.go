package internal

import (
	"golang.org/x/tools/go/ssa"
	"go/types"
	"go/token"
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
	Panicked      bool
	Steps         int
	CurrentBlock     *ssa.BasicBlock
	PrevBlock        *ssa.BasicBlock
	InstructionIndex int
}

type CallStackFrame struct {
	Function    *ssa.Function
	LocalMemory map[string]symbolic.SymbolicExpression
	ReturnValue symbolic.SymbolicExpression
}

func (interpreter *Interpreter) interpretDynamically(element ssa.Instruction) []Interpreter {
	switch instruction := element.(type) {
	case *ssa.BinOp:
		left := interpreter.resolveExpression(instruction.X)
		right := interpreter.resolveExpression(instruction.Y)
		result := buildBinaryExpression(left, right, binaryOperatorOf(instruction.Op))
		interpreter.storeValue(instruction, result)
		interpreter.InstructionIndex++
		return []Interpreter{*interpreter}

	case *ssa.UnOp:
		if instruction.Op == token.MUL {
			panic("symbolic memory is not supported in homework 3: pointer load")
		}
		operand := interpreter.resolveExpression(instruction.X)
		var result symbolic.SymbolicExpression
		switch instruction.Op {
		case token.NOT:
			if value, ok := operand.(*symbolic.BoolConstant); ok {
				result = symbolic.NewBoolConstant(!value.Value)
			} else {
				result = symbolic.NewUnaryOperation(operand, symbolic.UNARY_NOT)
			}
		case token.XOR:
			if value, ok := operand.(*symbolic.IntConstant); ok {
				result = symbolic.NewIntConstant(^value.Value)
			} else {
				result = symbolic.NewUnaryOperation(operand, symbolic.UNARY_BIT_NOT)
			}
		default:
			if value, ok := operand.(*symbolic.IntConstant); ok {
				result = symbolic.NewIntConstant(-value.Value)
			} else {
				result = symbolic.NewUnaryOperation(operand, symbolic.UNARY_NEG)
			}
		}
		interpreter.storeValue(instruction, result)
		interpreter.InstructionIndex++
		return []Interpreter{*interpreter}

	case *ssa.Convert:
		operand := interpreter.resolveExpression(instruction.X)
		result := buildConvertExpression(operand, expressionTypeOf(instruction.Type()))
		interpreter.storeValue(instruction, result)
		interpreter.InstructionIndex++
		return []Interpreter{*interpreter}

	case *ssa.ChangeType:
		operand := interpreter.resolveExpression(instruction.X)
		result := buildConvertExpression(operand, expressionTypeOf(instruction.Type()))
		interpreter.storeValue(instruction, result)
		interpreter.InstructionIndex++
		return []Interpreter{*interpreter}

	case *ssa.MakeInterface:
		interpreter.storeValue(instruction, interpreter.resolveExpression(instruction.X))
		interpreter.InstructionIndex++
		return []Interpreter{*interpreter}

	case *ssa.Panic:
		interpreter.Panicked = true
		interpreter.Finished = true
		return []Interpreter{*interpreter}

	case *ssa.Return:
		values := make([]symbolic.SymbolicExpression, len(instruction.Results))
		for index, result := range instruction.Results {
			values[index] = interpreter.resolveExpression(result)
		}
		frame := &interpreter.CallStack[len(interpreter.CallStack)-1]
		if len(values) != 1 {
			panic("returning tuple is not supported")
		}
		frame.ReturnValue = values[0]
		interpreter.Finished = true
		return []Interpreter{*interpreter}

	case *ssa.Call:
		switch instruction.Call.Value.(*ssa.Builtin).Name() {
		case "panic":
			interpreter.Panicked = true
			interpreter.Finished = true
			return []Interpreter{*interpreter}

		case "println", "print":
			interpreter.InstructionIndex++
			return []Interpreter{*interpreter}
		}
		panic("non-builtin calls are unsupported")

	case *ssa.Phi:
		// phi nodes always placed before other instruction in each basic block
		// when we meet first, interpret all block of phi's together
		predecessors := instruction.Block().Preds
		predecessorIndex := -1
		for index, predecessor := range predecessors {
			if predecessor == interpreter.PrevBlock {
				predecessorIndex = index
				break
			}
		}

		instructions := instruction.Block().Instrs
		var results []symbolic.SymbolicExpression
		for index := interpreter.InstructionIndex; index < len(instructions); index++ {
			phi, ok := instructions[index].(*ssa.Phi)
			if ok {
				results = append(results, interpreter.resolveExpression(phi.Edges[predecessorIndex]))
			} else {
				break
			}
		}

		for index, result := range results {
			phi := instructions[interpreter.InstructionIndex+index].(*ssa.Phi)
			interpreter.storeValue(phi, result)
		}

		interpreter.InstructionIndex += len(results)
		return []Interpreter{*interpreter}

	case *ssa.If:
		condition := interpreter.resolveExpression(instruction.Cond)
		if constant, ok := condition.(*symbolic.BoolConstant); ok {
			target := interpreter.CurrentBlock.Succs[1]
			if constant.Value {
				target = interpreter.CurrentBlock.Succs[0]
			}
			interpreter.transitionTo(target)
			return []Interpreter{*interpreter}
		}

		trueState := interpreter.clone()
		trueState.transitionTo(interpreter.CurrentBlock.Succs[0])
		trueState.PathCondition = conjoinConditions(trueState.PathCondition, condition)

		falseState := interpreter.clone()
		falseState.transitionTo(interpreter.CurrentBlock.Succs[1])
		var falseCondition symbolic.SymbolicExpression = symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{condition}, symbolic.NOT)
		if logical, ok := condition.(*symbolic.LogicalOperation); ok && logical.Operator == symbolic.NOT && len(logical.Operands) == 1 {
			falseCondition = logical.Operands[0]
		}
		falseState.PathCondition = conjoinConditions(falseState.PathCondition, falseCondition)

		states := make([]Interpreter, 0, 2)
		states = append(states, trueState)
		states = append(states, falseState)
		return states

	case *ssa.Jump:
		if len(interpreter.CurrentBlock.Succs) > 0 {
			interpreter.transitionTo(interpreter.CurrentBlock.Succs[0])
		} else {
			interpreter.Finished = true
		}
		return []Interpreter{*interpreter}

	}

	panic("unimplemented ssa instr")
}

func (interpreter *Interpreter) storeValue(value ssa.Value, expr symbolic.SymbolicExpression) {
	interpreter.Values[value] = expr
	if value.Name() != "" {
		frame := &interpreter.CallStack[len(interpreter.CallStack)-1]
		frame.LocalMemory[value.Name()] = expr
	}
}

func (interpreter *Interpreter) resolveExpression(value ssa.Value) symbolic.SymbolicExpression {
	if expr, ok := interpreter.Values[value]; ok {
		return expr
	}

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
	return interpreter.CurrentBlock.Instrs[interpreter.InstructionIndex]
}

func (interpreter *Interpreter) clone() Interpreter {
	cloned := *interpreter
	cloned.Values = make(map[ssa.Value]symbolic.SymbolicExpression, len(interpreter.Values))
	for key, value := range interpreter.Values {
		cloned.Values[key] = value
	}
	cloned.CallStack = make([]CallStackFrame, len(interpreter.CallStack))
	for index, frame := range interpreter.CallStack {
		copied := frame
		copied.LocalMemory = make(map[string]symbolic.SymbolicExpression, len(frame.LocalMemory))
		for key, value := range frame.LocalMemory {
			copied.LocalMemory[key] = value
		}
		cloned.CallStack[index] = copied
	}
	return cloned
}

func (interpreter *Interpreter) transitionTo(target *ssa.BasicBlock) {
	interpreter.PrevBlock = interpreter.CurrentBlock
	interpreter.CurrentBlock = target
	interpreter.InstructionIndex = 0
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

func buildConvertExpression(operand symbolic.SymbolicExpression, target symbolic.ExpressionType) symbolic.SymbolicExpression {
	if operand.Type() == target {
		return operand
	}
	return symbolic.NewConvertOperation(operand, target)
}

func buildBinaryExpression(left, right symbolic.SymbolicExpression, op symbolic.BinaryOperator) symbolic.SymbolicExpression {
	if folded, ok := foldBinary(left, right, op); ok {
		return folded
	}
	return symbolic.NewBinaryOperation(left, right, op)
}

func foldBinary(left, right symbolic.SymbolicExpression, op symbolic.BinaryOperator) (symbolic.SymbolicExpression, bool) {
	leftInt, leftIsInt := left.(*symbolic.IntConstant)
	rightInt, rightIsInt := right.(*symbolic.IntConstant)
	if leftIsInt && rightIsInt {
		a, b := leftInt.Value, rightInt.Value
		switch op {
		case symbolic.ADD:
			return symbolic.NewIntConstant(a + b), true
		case symbolic.SUB:
			return symbolic.NewIntConstant(a - b), true
		case symbolic.MUL:
			return symbolic.NewIntConstant(a * b), true
		case symbolic.DIV:
			if b == 0 {
				return nil, false
			}
			return symbolic.NewIntConstant(a / b), true
		case symbolic.MOD:
			if b == 0 {
				return nil, false
			}
			return symbolic.NewIntConstant(a % b), true
		case symbolic.EQ:
			return symbolic.NewBoolConstant(a == b), true
		case symbolic.NE:
			return symbolic.NewBoolConstant(a != b), true
		case symbolic.LT:
			return symbolic.NewBoolConstant(a < b), true
		case symbolic.LE:
			return symbolic.NewBoolConstant(a <= b), true
		case symbolic.GT:
			return symbolic.NewBoolConstant(a > b), true
		case symbolic.GE:
			return symbolic.NewBoolConstant(a >= b), true
		case symbolic.BIT_AND:
			return symbolic.NewIntConstant(a & b), true
		case symbolic.BIT_OR:
			return symbolic.NewIntConstant(a | b), true
		case symbolic.BIT_XOR:
			return symbolic.NewIntConstant(a ^ b), true
		case symbolic.BIT_CLEAR:
			return symbolic.NewIntConstant(a &^ b), true
		case symbolic.SHL:
			if b < 0 || b >= 64 {
				return symbolic.NewIntConstant(0), true
			}
			return symbolic.NewIntConstant(a << uint(b)), true
		case symbolic.SHR:
			if b < 0 || b >= 64 {
				if a < 0 {
					return symbolic.NewIntConstant(-1), true
				}
				return symbolic.NewIntConstant(0), true
			}
			return symbolic.NewIntConstant(a >> uint(b)), true
		}
	}

	leftBool, leftIsBool := left.(*symbolic.BoolConstant)
	rightBool, rightIsBool := right.(*symbolic.BoolConstant)
	if leftIsBool && rightIsBool {
		switch op {
		case symbolic.EQ:
			return symbolic.NewBoolConstant(leftBool.Value == rightBool.Value), true
		case symbolic.NE:
			return symbolic.NewBoolConstant(leftBool.Value != rightBool.Value), true
		}
	}

	return nil, false
}

func binaryOperatorOf(op token.Token) symbolic.BinaryOperator {
	switch op {
	case token.ADD:
		return symbolic.ADD
	case token.SUB:
		return symbolic.SUB
	case token.MUL:
		return symbolic.MUL
	case token.QUO:
		return symbolic.DIV
	case token.REM:
		return symbolic.MOD
	case token.EQL:
		return symbolic.EQ
	case token.NEQ:
		return symbolic.NE
	case token.LSS:
		return symbolic.LT
	case token.LEQ:
		return symbolic.LE
	case token.GTR:
		return symbolic.GT
	case token.GEQ:
		return symbolic.GE
	case token.AND:
		return symbolic.BIT_AND
	case token.OR:
		return symbolic.BIT_OR
	case token.XOR:
		return symbolic.BIT_XOR
	case token.AND_NOT:
		return symbolic.BIT_CLEAR
	case token.SHL:
		return symbolic.SHL
	case token.SHR:
		return symbolic.SHR
	default:
		return symbolic.ADD
	}
}

func conjoinConditions(existing, condition symbolic.SymbolicExpression) symbolic.SymbolicExpression {
	if existing == nil {
		return condition
	}
	if constant, ok := existing.(*symbolic.BoolConstant); ok {
		if !constant.Value {
			return existing
		}
		return condition
	}
	if constant, ok := condition.(*symbolic.BoolConstant); ok {
		if !constant.Value {
			return condition
		}
		return existing
	}
	if existing.String() == condition.String() {
		return existing
	}
	return symbolic.NewLogicalOperation([]symbolic.SymbolicExpression{existing, condition}, symbolic.AND)
}
