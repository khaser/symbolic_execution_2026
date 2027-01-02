package translator

import (
	"github.com/ebukreev/go-z3/z3"
	"symbolic-execution-course/internal/symbolic"
)

func (zt *Z3Translator) VisitConditional(expr *symbolic.Conditional) interface{} {
	condition, ok := expr.Condition.Accept(zt).(z3.Bool)
	if !ok {
		return nil
	}
	then, ok := expr.Then.Accept(zt).(z3.Value)
	if !ok {
		return nil
	}
	otherwise, ok := expr.Else.Accept(zt).(z3.Value)
	if !ok {
		return nil
	}
	return condition.IfThenElse(then, otherwise)
}
