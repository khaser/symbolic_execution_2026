package ssa

import (
	"testing"

	gossa "golang.org/x/tools/go/ssa"
)

func TestParseAndBuildSSAIfElse(t *testing.T) {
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
	builder := NewBuilder()
	fn, err := builder.ParseAndBuildSSA(source, "testFunction")
	if err != nil {
		t.Fatalf("ParseAndBuildSSA returned error: %v", err)
	}
	if fn.Name() != "testFunction" {
		t.Fatalf("got function name %q, want %q", fn.Name(), "testFunction")
	}
	if len(fn.Blocks) < 3 {
		t.Fatalf("expected at least 3 basic blocks, got %d", len(fn.Blocks))
	}
	if len(fn.Blocks[0].Preds) != 0 {
		t.Fatalf("entry block should have no predecessors, got %d", len(fn.Blocks[0].Preds))
	}
	if len(fn.Blocks[0].Succs) != 2 {
		t.Fatalf("entry block should have 2 successors, got %d", len(fn.Blocks[0].Succs))
	}

	for _, block := range fn.Blocks {
		if len(block.Instrs) == 0 {
			t.Errorf("block %d has no instructions", block.Index)
		}
		for _, succ := range block.Succs {
			if !containsBlock(succ.Preds, block) {
				t.Errorf("block %d -> %d edge is not reciprocal", block.Index, succ.Index)
			}
		}
		for _, pred := range block.Preds {
			if !containsBlock(pred.Succs, block) {
				t.Errorf("block %d <- %d edge is not reciprocal", block.Index, pred.Index)
			}
		}
	}
}

func TestParseAndBuildSSALoop(t *testing.T) {
	source := `
package main

func sum(n int) int {
	sum := 0
	for i := 0; i < n; i++ {
		sum += i
	}
	return sum
}
`
	builder := NewBuilder()
	fn, err := builder.ParseAndBuildSSA(source, "sum")
	if err != nil {
		t.Fatalf("ParseAndBuildSSA returned error: %v", err)
	}
	if len(fn.Blocks) < 4 {
		t.Fatalf("expected at least 4 basic blocks for a loop, got %d", len(fn.Blocks))
	}

	hasCycle := false
	for _, block := range fn.Blocks {
		for _, succ := range block.Succs {
			if succ.Index <= block.Index {
				hasCycle = true
			}
		}
	}
	if !hasCycle {
		t.Fatal("expected a back edge in the loop CFG")
	}
}

func TestParseAndBuildSSAWithImport(t *testing.T) {
	source := `
package main

import "strings"

func check(s string) bool {
	return strings.HasPrefix(s, "abc")
}
`
	builder := NewBuilder()
	fn, err := builder.ParseAndBuildSSA(source, "check")
	if err != nil {
		t.Fatalf("ParseAndBuildSSA returned error: %v", err)
	}
	if len(fn.Blocks) == 0 {
		t.Fatal("expected at least one basic block")
	}
}

func TestParseAndBuildSSASameBuilderReuse(t *testing.T) {
	source := `
package main

func add(x, y int) int {
	return x + y
}
`
	builder := NewBuilder()
	for i := 0; i < 2; i++ {
		fn, err := builder.ParseAndBuildSSA(source, "add")
		if err != nil {
			t.Fatalf("call %d: ParseAndBuildSSA returned error: %v", i, err)
		}
		if len(fn.Blocks) != 1 {
			t.Fatalf("call %d: expected 1 basic block, got %d", i, len(fn.Blocks))
		}
	}
}

func TestParseAndBuildSSAErrors(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		funcName string
	}{
		{
			name:     "syntax error",
			source:   `package main; func broken( {`,
			funcName: "broken",
		},
		{
			name:     "type error",
			source:   `package main; func bad() { var x int = "string"; _ = x }`,
			funcName: "bad",
		},
		{
			name:     "missing function",
			source:   `package main; func existing() {}`,
			funcName: "missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewBuilder()
			fn, err := builder.ParseAndBuildSSA(tt.source, tt.funcName)
			if err == nil {
				t.Fatalf("expected error, got function %v", fn)
			}
		})
	}
}

func containsBlock(blocks []*gossa.BasicBlock, target *gossa.BasicBlock) bool {
	for _, block := range blocks {
		if block == target {
			return true
		}
	}
	return false
}
