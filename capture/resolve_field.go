package capture

import (
	"reflect"

	"github.com/qlustra/intel/inspect"
	"github.com/qlustra/intel/logic"
)

// ResolvedField describes a struct field reached by a static index path from a
// root struct type. Type captures the terminal field's exact type (without
// dereferencing a terminal pointer), and Names records each Go struct field
// name along the path in order.
type ResolvedField struct {
	Type  *TypeInterrogator
	Names []string
}

// ResolveFieldType walks index from root without constructing a live value,
// following Go field-index semantics. root must capture a struct type, and
// index must be a non-empty valid path from root. A single intermediate
// pointer to a struct is dereferenced when descending; a terminal pointer
// field is preserved as-is.
//
// ResolveFieldType inspects types only; success does not guarantee that a live
// instance has non-nil intermediate pointers or that the terminal field is
// exported and writable. It does not modify index.
func ResolveFieldType(root *TypeInterrogator, index []int) (ResolvedField, logic.Check) {
	if check := validateStructRoot(root); !check.OK() {
		return ResolvedField{}, check
	}
	field, names, check := walkFieldPath(root.typ, index)
	if !check.OK() {
		return ResolvedField{}, check
	}
	return ResolvedField{
		Type:  TypeReflection(field.Type),
		Names: names,
	}, logic.Ok()
}

// ResolveField captures a writable, accessible field in the supplied instance,
// not a copy. The instance must be a non-nil pointer whose element type is
// exactly the struct type captured by expectedRoot.
//
// index is the full Go field index path from that struct, including embedding
// steps for a promoted field. Non-nil intermediate pointers are followed;
// nil intermediate pointers cause failure and are not allocated. A pointer
// field at the end of the path is captured as a field slot, even if it is nil.
//
// A failed check returns no handle. ResolveField checks that the path can be
// used on this instance, not where the path came from. It does not modify the
// instance or the supplied index.
func ResolveField(instance any, expectedRoot *TypeInterrogator, index []int) (*ValueInterrogator, logic.Check) {
	if check := validateStructRoot(expectedRoot); !check.OK() {
		return nil, check
	}
	value := reflect.ValueOf(instance)
	if !value.IsValid() || value.Kind() != reflect.Pointer || value.IsNil() || value.Type().Elem() != expectedRoot.typ {
		return nil, logic.Nope(ValueTypeMismatchCode, "instance root type must be a non-nil pointer to the exact expected struct type")
	}
	field, _, check := walkFieldPath(expectedRoot.typ, index)
	if !check.OK() {
		return nil, check
	}
	field.Index = append([]int(nil), index...)
	root, check := Value(instance)
	if !check.OK() {
		return nil, check
	}
	structure, check := root.AsStruct()
	if !check.OK() {
		return nil, check
	}
	return structure.Field(inspect.CaptureFieldDescriptor(field))
}

func validateStructRoot(root *TypeInterrogator) logic.Check {
	if root == nil || root.TypeInspector == nil || root.typ == nil ||
		root.CapturedType() != root.typ || root.typ.Kind() != reflect.Struct {
		return logic.Nope(ValueTypeMismatchCode, "expected root type is not valid struct metadata")
	}
	return logic.Ok()
}

func walkFieldPath(root reflect.Type, index []int) (reflect.StructField, []string, logic.Check) {
	if len(index) == 0 {
		return reflect.StructField{}, nil, logic.Nope(FieldPathInvalidCode, "empty field path")
	}
	typ := root
	var field reflect.StructField
	names := make([]string, 0, len(index))
	for n, step := range index {
		if typ.Kind() != reflect.Struct || step < 0 || step >= typ.NumField() {
			return reflect.StructField{}, nil, logic.Nope(FieldPathInvalidCode, "invalid field index path")
		}
		field = typ.Field(step)
		names = append(names, field.Name)
		if n < len(index)-1 {
			typ = field.Type
			if typ.Kind() == reflect.Pointer {
				typ = typ.Elem()
			}
		}
	}
	return field, names, logic.Ok()
}
