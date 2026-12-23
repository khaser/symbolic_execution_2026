package internal

import (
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
			t.Fatalf("unexpected state: %+v", state)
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
