package symbolic

import "slices"

// ObjectType is an immutable layout. Constructors reject unknown slot types.
// Fields are private so aliases cannot change an object's schema after creation.
type ObjectType struct {
	kind   ExpressionType
	fields []ExpressionType
	length int
	elem   ExpressionType
}

func NewStructType(fields ...ExpressionType) *ObjectType {
	for _, field := range fields {
		checkSlotType(field)
	}
	return &ObjectType{kind: StructType, fields: slices.Clone(fields)}
}

func NewArrayType(length int, elem ExpressionType) *ObjectType {
	if length < 0 {
		panic("negative array length")
	}
	checkSlotType(elem)
	return &ObjectType{kind: ArrayType, length: length, elem: elem}
}

func checkSlotType(tpe ExpressionType) {
	switch tpe {
	case IntType, BoolType, FloatType, StringType, RefType:
	default:
		panic("memory slots require a supported scalar or reference type")
	}
}

func (a *ObjectType) SameLayout(b *ObjectType) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.kind == b.kind && a.length == b.length && a.elem == b.elem && slices.Equal(a.fields, b.fields)
}

func (layout *ObjectType) Validate() {
	if layout == nil || (layout.kind != StructType && layout.kind != ArrayType) {
		panic("memory references require a complete object layout")
	}
}

func (layout *ObjectType) Kind() ExpressionType {
	layout.Validate()
	return layout.kind
}

func (layout *ObjectType) SlotCount() int {
	if layout.Kind() == ArrayType {
		return layout.length
	}
	return len(layout.fields)
}

func (layout *ObjectType) SlotType(index int, kind ExpressionType) ExpressionType {
	layout.Validate()
	if index < 0 || kind != layout.kind {
		panic("invalid memory access")
	}
	if kind == ArrayType {
		if index >= layout.length {
			panic("array index out of bounds")
		}
		return layout.elem
	}
	if index >= len(layout.fields) {
		panic("field index out of bounds")
	}
	return layout.fields[index]
}
