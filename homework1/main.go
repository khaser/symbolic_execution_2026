// Демонстрационная программа для тестирования SSA построения
package main

import (
	"fmt"
	"log"
	"strings"

	"symbolic-execution-course/internal/ssa"

	gossa "golang.org/x/tools/go/ssa"
)

func formatBlocks(blocks []*gossa.BasicBlock) string {
	if len(blocks) == 0 {
		return "none"
	}
	ids := make([]string, len(blocks))
	for i, block := range blocks {
		ids[i] = fmt.Sprintf("%d", block.Index)
	}
	return strings.Join(ids, ", ")
}

func printCFG(fn *gossa.Function) {
	fmt.Printf("\n=== CFG of function %s ===\n", fn.Name())
	fmt.Printf("Blocks: %d\n", len(fn.Blocks))

	for _, block := range fn.Blocks {
		fmt.Printf("\nBlock %d:\n", block.Index)
		fmt.Printf("  predecessors: [%s]\n", formatBlocks(block.Preds))
		fmt.Printf("  successors:   [%s]\n", formatBlocks(block.Succs))

		for _, instr := range block.Instrs {
			fmt.Printf("  %T: %s\n", instr, instr.String())
		}
	}
}

func main() {
	fmt.Println("=== SSA Builder Demo ===")

	// Пример исходного кода для анализа
	source := `
package main

func testFunction(x int) int {
	if x > 0 {
		return x * 2
	} else {
		return x * -1
	}
}
`

	// Создаём builder для SSA
	builder := ssa.NewBuilder()

	// Строим SSA из исходного кода
	graph, err := builder.ParseAndBuildSSA(source, "testFunction")
	if err != nil {
		log.Fatalf("Ошибка построения SSA: %v", err)
	}
	fmt.Printf("CFG построен для функции с %d блоками\n", len(graph.Blocks))
	printCFG(graph)
}
