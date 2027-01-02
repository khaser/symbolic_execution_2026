package memory

import (
	"testing"

	"symbolic-execution-course/internal/symbolic"
)

func TestSymbolicReferenceTypesBeforeAnyWrite(t *testing.T) {
	mem := NewSymbolicMemory()
	fields := []symbolic.ExpressionType{symbolic.BoolType, symbolic.StringType, symbolic.FloatType, symbolic.RefType}
	layout := symbolic.NewStructType(fields...)
	fields[0] = symbolic.IntType // Constructor must own its metadata.
	p := mem.NewSymbolicReference("p", layout)
	if p.Layout != layout {
		t.Fatal("reference must carry its layout directly")
	}
	for i, want := range []symbolic.ExpressionType{symbolic.BoolType, symbolic.StringType, symbolic.FloatType, symbolic.RefType} {
		if got := mem.GetFieldValue(p, i); got.Type() != want {
			t.Fatalf("field %d: type=%s want=%s", i, got.Type(), want)
		}
	}
	a := mem.NewSymbolicReference("a", symbolic.NewArrayType(2, symbolic.BoolType))
	if got := mem.GetFromArray(a, 1); got.Type() != symbolic.BoolType {
		t.Fatalf("unexpected array default: %s (%s)", got, got.Type())
	}
	// An unrelated write cannot change either schema or default value.
	before := mem.GetFieldValue(p, 0).String()
	other := mem.Allocate(symbolic.NewStructType(symbolic.IntType))
	mem.AssignField(other, 0, symbolic.NewIntConstant(42))
	if got := mem.GetFieldValue(p, 0); got.Type() != symbolic.BoolType || got.String() != before {
		t.Fatalf("unrelated write changed default: %s", got)
	}
}

func TestTypedReferenceRegistrationValidation(t *testing.T) {
	for name, action := range map[string]func(){
		"unknown field":      func() { symbolic.NewStructType(symbolic.UnknownType) },
		"unknown element":    func() { symbolic.NewArrayType(2, symbolic.UnknownType) },
		"aggregate slot":     func() { symbolic.NewStructType(symbolic.StructType) },
		"negative length":    func() { symbolic.NewArrayType(-1, symbolic.IntType) },
		"missing layout":     func() { mem := NewSymbolicMemory(); mem.Allocate(nil) },
		"empty layout value": func() { mem := NewSymbolicMemory(); mem.Allocate(&symbolic.ObjectType{}) },
		"empty name":         func() { mem := NewSymbolicMemory(); mem.NewSymbolicReference("", symbolic.NewStructType()) },
		"unregistered": func() {
			mem := NewSymbolicMemory()
			mem.GetFieldValue(&symbolic.Ref{Name: "raw", TargetType: symbolic.StructType}, 0)
		},
		"change schema": func() {
			mem := NewSymbolicMemory()
			mem.NewSymbolicReference("p", symbolic.NewStructType(symbolic.IntType))
			mem.NewSymbolicReference("p", symbolic.NewStructType(symbolic.BoolType))
		},
		"symbolic bounds": func() {
			mem := NewSymbolicMemory()
			a := mem.NewSymbolicReference("a", symbolic.NewArrayType(1, symbolic.IntType))
			mem.GetFromArray(a, 1)
		},
		"wrong symbolic value": func() {
			mem := NewSymbolicMemory()
			p := mem.NewSymbolicReference("p", symbolic.NewStructType(symbolic.BoolType))
			mem.AssignField(p, 0, symbolic.NewIntConstant(1))
		},
		"changed reference layout": func() {
			mem := NewSymbolicMemory()
			p := mem.Allocate(symbolic.NewStructType(symbolic.IntType))
			p.Layout = symbolic.NewStructType(symbolic.BoolType)
			mem.GetFieldValue(p, 0)
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			action()
		})
	}
}

func TestSameLayoutSymbolicAliasesAndClone(t *testing.T) {
	mem := NewSymbolicMemory()
	p := mem.NewSymbolicReference("p", symbolic.NewStructType(symbolic.BoolType))
	alias := mem.NewSymbolicReference("p", symbolic.NewStructType(symbolic.BoolType))
	mem.AssignField(alias, 0, symbolic.NewBoolConstant(true))
	if got := mem.GetFieldValue(p, 0).String(); got != "true" {
		t.Fatal(got)
	}
	branch := mem.Clone()
	branch.AssignField(p, 0, symbolic.NewBoolConstant(false))
	branch.NewSymbolicReference("branchOnly", symbolic.NewStructType(symbolic.IntType))
	if got := mem.GetFieldValue(p, 0).String(); got != "true" {
		t.Fatal(got)
	}
	if got := branch.GetFieldValue(p, 0).String(); got != "false" {
		t.Fatal(got)
	}
	for _, known := range mem.references {
		if !known.Concrete && known.Name == "branchOnly" {
			t.Fatal("registration leaked")
		}
	}
}
