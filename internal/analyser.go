package internal

import (
	"fmt"
	"container/heap"

	"golang.org/x/tools/go/ssa"
	ssabuilder "symbolic-execution-course/internal/ssa"
	"symbolic-execution-course/internal/translator"
	"symbolic-execution-course/internal/symbolic"
)

const (
	maxPathSteps  = 300
	maxTotalSteps = 100000
	maxResults    = 2000
)

type Analyser struct {
	Package      *ssa.Package
	StatesQueue  PriorityQueue
	PathSelector PathSelector
	Results      []Interpreter
	Z3Translator *translator.Z3Translator
}

func Analyse(source string, functionName string) []Interpreter {
	builder := ssabuilder.NewBuilder()
	function, err := builder.ParseAndBuildSSA(source, functionName)
	if err != nil {
		return []Interpreter{}
	}

	analyser := &Analyser{
		Package:      function.Pkg,
		PathSelector: &DfsPathSelector{},
		Z3Translator: translator.NewZ3Translator(),
	}
	defer analyser.Z3Translator.Close()

	initialStates := createInitialStates(function, analyser)
	heap.Init(&analyser.StatesQueue)
	for _, state := range initialStates {
		priority := analyser.PathSelector.CalculatePriority(state)
		heap.Push(&analyser.StatesQueue, &Item{value: state, priority: priority})
	}

	totalSteps := 0
	for analyser.StatesQueue.Len() > 0 && totalSteps < maxTotalSteps && len(analyser.Results) < maxResults {
		item := heap.Pop(&analyser.StatesQueue).(*Item)
		interpreter := item.value

		if interpreter.Finished {
			analyser.Results = append(analyser.Results, interpreter)
			continue
		}

		instruction := interpreter.currentInstruction()
		nextStates := interpreter.interpretDynamically(instruction)
		totalSteps++

		for _, next := range nextStates {
			next.Steps++
			if next.Finished {
				analyser.Results = append(analyser.Results, next)
				continue
			}
			if next.Steps >= maxPathSteps {
				continue
			}
			priority := analyser.PathSelector.CalculatePriority(next)
			heap.Push(&analyser.StatesQueue, &Item{value: next, priority: priority})
		}
	}

	return analyser.Results
}

func createInitialStates(function *ssa.Function, analyser *Analyser) []Interpreter {
	if function == nil || len(function.Blocks) == 0 {
		return []Interpreter{}
	}

	values := make(map[ssa.Value]symbolic.SymbolicExpression)
	localMemory := make(map[string]symbolic.SymbolicExpression)
	if function.Signature != nil {
		for index, param := range function.Params {
			expr := symbolic.NewSymbolicVariable(param.Name(), expressionTypeOf(param.Type()))
			values[param] = expr
			name := param.Name()
			if name == "" {
				name = fmt.Sprintf("arg%d", index)
			}
			localMemory[name] = expr
		}
	}

	initial := Interpreter{
		Analyser:     analyser,
		Values:       values,
		CurrentBlock: function.Blocks[0],
		CallStack: []CallStackFrame{{
			Function:    function,
			LocalMemory: localMemory,
		}},
	}
	return []Interpreter{initial}
}

