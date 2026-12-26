package memory

import (
	"fmt"

	"symbolic-execution-course/internal/symbolic"
)

type Memory interface {
	Allocate(tpe symbolic.ExpressionType) *symbolic.Ref
	AssignField(ref *symbolic.Ref, fieldIdx int, value symbolic.SymbolicExpression)
	GetFieldValue(ref *symbolic.Ref, fieldIdx int) symbolic.SymbolicExpression
	AssignToArray(ref *symbolic.Ref, index int, value symbolic.SymbolicExpression)
	GetFromArray(ref *symbolic.Ref, index int) symbolic.SymbolicExpression
}

type object struct {
	kind   symbolic.ExpressionType
	fields []symbolic.ExpressionType
	length int // -1 means that no fixed array length was specified.
	elem   symbolic.ExpressionType
}

type write struct {
	ref   symbolic.Ref
	index int
	kind  symbolic.ExpressionType
	value symbolic.SymbolicExpression
}

type SymbolicMemory struct {
	objects map[int]object
	writes  []write
	nextID  int
}

// static interface check
var _ Memory = (*SymbolicMemory)(nil)

func NewSymbolicMemory() SymbolicMemory {
	return SymbolicMemory{objects: make(map[int]object)}
}

func (mem *SymbolicMemory) Allocate(tpe symbolic.ExpressionType) *symbolic.Ref {
	if mem.objects == nil {
		mem.objects = make(map[int]object)
	}
	mem.nextID++ // Address zero is reserved for nil.
	mem.objects[mem.nextID] = object{kind: tpe, length: -1, elem: symbolic.IntType}
	return &symbolic.Ref{ID: mem.nextID, Concrete: true, TargetType: tpe}
}

func (mem *SymbolicMemory) AllocateStruct(fields []symbolic.ExpressionType) *symbolic.Ref {
	ref := mem.Allocate(symbolic.StructType)
	obj := mem.objects[ref.ID]
	obj.fields = append([]symbolic.ExpressionType{}, fields...)
	mem.objects[ref.ID] = obj
	return ref
}

func (mem *SymbolicMemory) AllocateArray(length int, elem symbolic.ExpressionType) *symbolic.Ref {
	if length < 0 {
		panic("negative array length")
	}
	ref := mem.Allocate(symbolic.ArrayType)
	obj := mem.objects[ref.ID]
	obj.length, obj.elem = length, elem
	mem.objects[ref.ID] = obj
	return ref
}

func (mem *SymbolicMemory) Clone() *SymbolicMemory {
	cloned := NewSymbolicMemory()
	cloned.nextID = mem.nextID
	cloned.writes = append([]write(nil), mem.writes...)
	for id, obj := range mem.objects {
		cloned.objects[id] = obj
	}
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
	if !ref.Concrete {
		if ref.Name == "" {
			panic("symbolic references need a name")
		}
		return symbolic.UnknownType
	}
	obj, ok := mem.objects[ref.ID]
	if !ok || obj.kind != kind {
		panic("unallocated or incompatible reference")
	}
	if kind == symbolic.ArrayType {
		if obj.length >= 0 && index >= obj.length {
			panic("array index out of bounds")
		}
		return obj.elem
	}
	if obj.fields != nil {
		if index >= len(obj.fields) {
			panic("field index out of bounds")
		}
		return obj.fields[index]
	}
	return symbolic.UnknownType
}

func (mem *SymbolicMemory) assign(ref *symbolic.Ref, index int, kind symbolic.ExpressionType, value symbolic.SymbolicExpression) {
	tpe := mem.slotType(ref, index, kind)
	if value == nil || (tpe != symbolic.UnknownType && value.Type() != tpe) {
		panic("incompatible memory value")
	}
	for _, w := range mem.writes {
		mayAlias := !ref.Concrete || !w.ref.Concrete || ref.ID == w.ref.ID
		if mayAlias && w.kind == kind && w.index == index && w.value.Type() != value.Type() {
			panic("potential aliases must use the same slot type")
		}
	}
	mem.writes = append(mem.writes, write{ref: *ref, index: index, kind: kind, value: value})
}

func (mem *SymbolicMemory) read(ref *symbolic.Ref, index int, kind symbolic.ExpressionType) symbolic.SymbolicExpression {
	tpe := mem.slotType(ref, index, kind)
	// TODO: remove this ugly kind recognition
	if tpe == symbolic.UnknownType {
		tpe = symbolic.IntType
		for _, w := range mem.writes {
			if w.kind == kind && w.index == index && !(ref.Concrete && w.ref.Concrete && ref.ID != w.ref.ID) {
				tpe = w.value.Type()
			}
		}
	}
	result := zero(tpe)
	for _, w := range mem.writes {
		if w.kind != kind || w.index != index || w.value.Type() != tpe {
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
