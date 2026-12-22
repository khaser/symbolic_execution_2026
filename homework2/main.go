// Демонстрационная программа для тестирования символьных выражений
package main

import (
	"fmt"
	"log"

	"symbolic-execution-course/internal/symbolic"
	"symbolic-execution-course/internal/translator"
)

func main() {
	fmt.Println("=== Symbolic Expressions Demo ===")

	// Создаём простые символьные выражения
	x := symbolic.NewSymbolicVariable("x", symbolic.IntType)
	y := symbolic.NewSymbolicVariable("y", symbolic.IntType)
	five := symbolic.NewIntConstant(5)

	// Создаём выражение: x + y > 5
	sum := symbolic.NewBinaryOperation(x, y, symbolic.ADD)
	condition := symbolic.NewBinaryOperation(sum, five, symbolic.GT)

	fmt.Printf("Expression: %s\n", condition.String())
	fmt.Printf("Expression type: %s\n", condition.Type())

	// Создаём Z3 транслятор
	tr := translator.NewZ3Translator()
	defer tr.Close()

	// Транслируем в Z3
	z3Expr, err := tr.TranslateExpression(condition)
	if err != nil {
		log.Fatalf("Failed to translate expression: %v", err)
	}
	fmt.Printf("Z3 expression created: %T (%v)\n", z3Expr, z3Expr)

	// Создаём более сложное выражение: (x > 0) && (y < 10)
	zero := symbolic.NewIntConstant(0)
	ten := symbolic.NewIntConstant(10)

	cond1 := symbolic.NewBinaryOperation(x, zero, symbolic.GT)
	cond2 := symbolic.NewBinaryOperation(y, ten, symbolic.LT)
	andExpr := symbolic.NewLogicalOperation(
		[]symbolic.SymbolicExpression{cond1, cond2},
		symbolic.AND,
	)

	fmt.Printf("Complex expression: %s\n", andExpr.String())

	// Транслируем сложное выражение
	z3AndExpr, err := tr.TranslateExpression(andExpr)
	if err != nil {
		log.Fatalf("Failed to translate complex expression: %v", err)
	}
	fmt.Printf("Complex Z3 expression created: %T (%v)\n", z3AndExpr, z3AndExpr)

	// Build expression: !(x == y)
	equality := symbolic.NewBinaryOperation(x, y, symbolic.EQ)
	negated := symbolic.NewLogicalOperation(
		[]symbolic.SymbolicExpression{equality},
		symbolic.NOT,
	)
	fmt.Printf("Negated expression: %s\n", negated.String())
	z3Negated, err := tr.TranslateExpression(negated)
	if err != nil {
		log.Fatalf("Failed to translate negated expression: %v", err)
	}
	fmt.Printf("Negated Z3 expression created: %T (%v)\n", z3Negated, z3Negated)
}
