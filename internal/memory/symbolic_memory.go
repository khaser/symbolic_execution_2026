package memory

import (
	"fmt"
	"sync/atomic"

	"symbolic-execution-course/internal/symbolic"
)

type Memory interface {
	Allocate(layout *symbolic.ObjectType) *symbolic.Ref
	NewSymbolicReference(name string, layout *symbolic.ObjectType) *symbolic.Ref
	ReferenceConstraints() []symbolic.SymbolicExpression
	AssignField(ref *symbolic.Ref, fieldIdx int, value symbolic.SymbolicExpression)
	GetFieldValue(ref *symbolic.Ref, fieldIdx int) symbolic.SymbolicExpression
	AssignToArray(ref *symbolic.Ref, index int, value symbolic.SymbolicExpression)
	GetFromArray(ref *symbolic.Ref, index int) symbolic.SymbolicExpression
}

type write struct {
	ref   symbolic.Ref
	index int
	value symbolic.SymbolicExpression
}

type SymbolicMemory struct {
	initialMemoryID uint64
	references      []symbolic.Ref
	writes          []write
	nextID          int
}

var nextInitialMemoryID atomic.Uint64

func (mem *SymbolicMemory) initialMemory() uint64 {
	if mem.initialMemoryID == 0 {
		mem.initialMemoryID = nextInitialMemoryID.Add(1)
	}
	return mem.initialMemoryID
}

// static interface check
var _ Memory = (*SymbolicMemory)(nil)

func NewSymbolicMemory() SymbolicMemory {
	return SymbolicMemory{}
}

func (mem *SymbolicMemory) Allocate(layout *symbolic.ObjectType) *symbolic.Ref {
	layout.Validate()
	mem.nextID++ // Address zero is reserved for nil.
	ref := symbolic.Ref{ID: mem.nextID, Concrete: true, TargetType: layout.Kind(), Layout: layout}
	mem.references = append(mem.references, ref)
	for index := 0; index < layout.SlotCount(); index++ {
		mem.writes = append(mem.writes, write{
			ref: ref, index: index, value: zero(layout.SlotType(index, layout.Kind())),
		})
	}
	return &ref
}

func (mem *SymbolicMemory) NewSymbolicReference(name string, layout *symbolic.ObjectType) *symbolic.Ref {
	layout.Validate()
	if name == "" {
		panic("symbolic references need a name")
	}
	ref := symbolic.Ref{Name: name, TargetType: layout.Kind(), Layout: layout}
	for _, previous := range mem.references {
		if !previous.Concrete && previous.Name == name {
			if !previous.Layout.SameLayout(layout) {
				panic("symbolic reference already has a different layout")
			}
			return &ref
		}
	}
	mem.references = append(mem.references, ref)
	return &ref
}

func (mem *SymbolicMemory) AllocateStruct(fields []symbolic.ExpressionType) *symbolic.Ref {
	return mem.Allocate(symbolic.NewStructType(fields...))
}

// ReferenceConstraints excludes aliases between incompatible object layouts.
// Assert these alongside path conditions when solving typed memory expressions.
// Regenerate after creating additional references or allocations.
func (mem *SymbolicMemory) ReferenceConstraints() []symbolic.SymbolicExpression {
	var constraints []symbolic.SymbolicExpression
	for i, a := range mem.references {
		for _, b := range mem.references[i+1:] {
			if !a.Layout.SameLayout(b.Layout) && !(a.Concrete && b.Concrete) {
				left, right := a, b
				constraints = append(constraints, symbolic.NewBinaryOperation(&left, &right, symbolic.NE))
			}
		}
	}
	return constraints
}

func (mem *SymbolicMemory) AllocateArray(length int, elem symbolic.ExpressionType) *symbolic.Ref {
	return mem.Allocate(symbolic.NewArrayType(length, elem))
}

func (mem *SymbolicMemory) Clone() *SymbolicMemory {
	cloned := NewSymbolicMemory()
	cloned.initialMemoryID = mem.initialMemory()
	cloned.nextID = mem.nextID
	cloned.writes = append([]write(nil), mem.writes...)
	cloned.references = append([]symbolic.Ref(nil), mem.references...)
	return &cloned
}

func (mem *SymbolicMemory) AssignField(ref *symbolic.Ref, index int, value symbolic.SymbolicExpression) {
	mem.assign(ref, index, symbolic.StructType, value)
}

func (mem *SymbolicMemory) GetFieldValue(ref *symbolic.Ref, index int) symbolic.SymbolicExpression {
	return mem.read(ref, index, symbolic.StructType)
}

func (mem *SymbolicMemory) AssignToArray(ref *symbolic.Ref, index int, value symbolic.SymbolicExpression) {
	mem.assign(ref, index, symbolic.ArrayType, value)
}

func (mem *SymbolicMemory) GetFromArray(ref *symbolic.Ref, index int) symbolic.SymbolicExpression {
	return mem.read(ref, index, symbolic.ArrayType)
}

func (mem *SymbolicMemory) slotType(ref *symbolic.Ref, index int, kind symbolic.ExpressionType) symbolic.ExpressionType {
	if ref == nil || ref.IsNull {
		panic("nil memory reference")
	}
	if index < 0 || ref.TargetType != kind {
		panic("invalid memory access")
	}
	ref.Layout.Validate()
	// Registration checks address ownership and rejects forged or changed layouts.
	// Slot metadata itself is read directly from the reference.
	for _, known := range mem.references {
		sameAddress := ref.Concrete == known.Concrete &&
			((ref.Concrete && ref.ID == known.ID) || (!ref.Concrete && ref.Name == known.Name))
		if sameAddress {
			if !ref.Layout.SameLayout(known.Layout) {
				panic("reference layout does not match its registered address")
			}
			return ref.Layout.SlotType(index, kind)
		}
	}
	panic("unregistered reference")
}

func (mem *SymbolicMemory) assign(ref *symbolic.Ref, index int, kind symbolic.ExpressionType, value symbolic.SymbolicExpression) {
	tpe := mem.slotType(ref, index, kind)
	if value == nil || value.Type() != tpe {
		panic("incompatible memory value")
	}
	mem.writes = append(mem.writes, write{ref: *ref, index: index, value: value})
}

func (mem *SymbolicMemory) read(ref *symbolic.Ref, index int, kind symbolic.ExpressionType) symbolic.SymbolicExpression {
	tpe := mem.slotType(ref, index, kind)
	var result symbolic.SymbolicExpression = &symbolic.InitialMemoryRead{
		MemoryID: mem.initialMemory(), Address: *ref, Index: index, ExprType: tpe,
	}
	for _, w := range mem.writes {
		if w.index != index || !w.ref.Layout.SameLayout(ref.Layout) {
			continue
		}
		if ref.Concrete && w.ref.Concrete {
			if ref.ID == w.ref.ID {
				result = w.value
			}
			continue
		}
		if !ref.Concrete && !w.ref.Concrete && ref.Name == w.ref.Name {
			result = w.value
			continue
		}
		address := *ref
		storedAddress := w.ref
		condition := symbolic.NewBinaryOperation(&address, &storedAddress, symbolic.EQ)
		result = symbolic.NewConditional(condition, w.value, result)
	}
	return result
}

func zero(tpe symbolic.ExpressionType) symbolic.SymbolicExpression {
	switch tpe {
	case symbolic.IntType:
		return symbolic.NewIntConstant(0)
	case symbolic.BoolType:
		return symbolic.NewBoolConstant(false)
	case symbolic.FloatType:
		return symbolic.NewFloatConstant(0)
	case symbolic.StringType:
		return symbolic.NewStringConstant("")
	case symbolic.RefType:
		return &symbolic.Ref{IsNull: true}
	default:
		panic(fmt.Sprintf("unsupported memory value type: %s", tpe))
	}
}
