package main

import (
	"fmt"
	"symbolic-execution-course/internal"
)

func main() {
	source := `
package main

func testFunction() int {
	a := 1
	b := 2
	for i := 0; i < 1; i++ {
		a, b = b, a
	}
	return a*10 + b
}
`

	result := internal.Analyse(source, "testFunction")
	for _, interpreter := range result {
		fmt.Println(interpreter)
	}
}
