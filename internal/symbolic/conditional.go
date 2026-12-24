package symbolic

import "fmt"

type Conditional struct {
	Condition SymbolicExpression
	Then      SymbolicExpression
	Else      SymbolicExpression
}

func NewConditional(condition, then, otherwise SymbolicExpression) *Conditional {
	if condition.Type() != BoolType || then.Type() != otherwise.Type() {
		panic("invalid conditional expression types")
	}
	return &Conditional{Condition: condition, Then: then, Else: otherwise}
}

func (c *Conditional) Type() ExpressionType { return c.Then.Type() }

func (c *Conditional) String() string {
	return fmt.Sprintf("ite(%s, %s, %s)", c.Condition, c.Then, c.Else)
}

func (c *Conditional) Accept(visitor Visitor) interface{} {
	if v, ok := visitor.(interface {
		VisitConditional(*Conditional) interface{}
	}); ok {
		return v.VisitConditional(c)
	}
	return nil
}
