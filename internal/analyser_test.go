package internal

import (
	"strings"
	"testing"

	"symbolic-execution-course/internal/symbolic"
)

func TestAnalyseBranching(t *testing.T) {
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
	results := Analyse(source, "testFunction")
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	seenPositive := false
	seenNonPositive := false
	for _, state := range results {
		if !state.Finished || state.Panicked {
			t.Fatalf("unexpected state: %s", state.String())
		}
		condition := state.PathCondition.String()
		switch condition {
		case "(x > 0)":
			seenPositive = true
			if got := state.CallStack[0].ReturnValue.String(); got != "(x * 2)" {
				t.Fatalf("unexpected positive result: %s", got)
			}
		case "!(x > 0)":
			seenNonPositive = true
			if got := state.CallStack[0].ReturnValue.String(); got != "(x * -1)" {
				t.Fatalf("unexpected non-positive result: %s", got)
			}
		default:
			t.Fatalf("unexpected path condition: %s", condition)
		}
	}
	if !seenPositive || !seenNonPositive {
		t.Fatalf("missing branch results: %v", results)
	}
}

func TestAnalyseConcreteLoop(t *testing.T) {
	source := `
package main

func sumLoop() int {
	result := 0
	for i := 0; i < 5; i++ {
		result += i
	}
	return result
}
`
	results := Analyse(source, "sumLoop")
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d: %v", len(results), results)
	}
	result := results[0].CallStack[0].ReturnValue
	if constant, ok := result.(*symbolic.IntConstant); !ok || constant.Value != 10 {
		t.Fatalf("expected 10, got %v (%T)", result, result)
	}
}

func TestAnalyseUnaryAndBitwise(t *testing.T) {
	source := `
package main

func testUnary(x int) int {
	y := -x
	z := ^y
	if z > 0 {
		return z
	}
	return y
}
`
	results := Analyse(source, "testUnary")
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	foundBitwise := false
	foundNeg := false
	for _, state := range results {
		if !state.Finished {
			t.Fatalf("expected finished state: %s", state.String())
		}
		result := state.CallStack[0].ReturnValue.String()
		if strings.Contains(result, "~") {
			foundBitwise = true
		}
		if result == "-x" {
			foundNeg = true
		}
		if state.PathCondition == nil {
			t.Fatalf("expected path condition for %s", state.String())
		}
	}
	if !foundBitwise || !foundNeg {
		t.Fatalf("unexpected results: %v", results)
	}
}

func TestAnalysePanicPath(t *testing.T) {
	source := `
package main

func guard(n int) int {
	if n > 10 {
		panic("too large")
	}
	return n
}
`
	results := Analyse(source, "guard")
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	panicCount := 0
	for _, state := range results {
		if state.Panicked {
			panicCount++
			if state.PathCondition.String() != "(n > 10)" {
				t.Fatalf("unexpected panic path: %s", state.PathCondition)
			}
		} else if state.PathCondition.String() != "!(n > 10)" {
			t.Fatalf("unexpected normal path: %s", state.PathCondition)
		}
	}
	if panicCount != 1 {
		t.Fatalf("expected one panic result, got %d", panicCount)
	}
}

func TestAnalyseFloatConversion(t *testing.T) {
	source := `
package main

func convert(a int) float64 {
	return float64(a) + 1.5
}
`
	results := Analyse(source, "convert")
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	result := results[0].CallStack[0].ReturnValue
	if result == nil || result.Type() != symbolic.FloatType {
		t.Fatalf("expected float result, got %v", result)
	}
}
