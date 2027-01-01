package inspect

import (
	"reflect"

	"github.com/qlustra/intel/logic"
)

// Kind returns the reflect.Kind of the captured type, or reflect.Invalid when
// the inspector or its captured type is nil.
func (i *TypeInspector) Kind() reflect.Kind {
	if i == nil || i.typ == nil {
		return reflect.Invalid
	}
	return i.typ.Kind()
}

// BitSize returns the bit width for numeric kinds (signed integers, unsigned
// integers including uintptr, floating-point, and complex numbers) and 0 for
// all other kinds or a nil type.
func (i *TypeInspector) BitSize() int {
	if i == nil || i.typ == nil {
		return 0
	}
	switch i.typ.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128:
		return i.typ.Bits()
	default:
		return 0
	}
}

// IsSignedIntKind reports whether the captured type's kind is any signed
// integer kind (Int, Int8, Int16, Int32, or Int64).
func (i *TypeInspector) IsSignedIntKind() bool {
	switch i.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return true
	default:
		return false
	}
}

// IsUnsignedIntKind reports whether the captured type's kind is any unsigned
// integer kind (Uint, Uint8, Uint16, Uint32, Uint64, or Uintptr).
func (i *TypeInspector) IsUnsignedIntKind() bool {
	switch i.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	default:
		return false
	}
}

// IsFloatKind reports whether the captured type's kind is Float32 or Float64.
func (i *TypeInspector) IsFloatKind() bool {
	switch i.Kind() {
	case reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

// IsComplexKind reports whether the captured type's kind is Complex64 or
// Complex128.
func (i *TypeInspector) IsComplexKind() bool {
	switch i.Kind() {
	case reflect.Complex64, reflect.Complex128:
		return true
	default:
		return false
	}
}

func (i *TypeInspector) IsPrimitiveKind() bool {
	return i.IsIntKind() || i.IsStringKind() || i.IsBoolKind()
}

func (i *TypeInspector) IsObjectKind() bool {
	return i.IsStructKind().OK() || i.IsChanKind() || i.IsSlice() || i.IsMapKind() || i.IsArrayKind()
}

func (i *TypeInspector) IsReferenceKind() bool {
	return i.IsPointerKind() || i.IsUnsafePointerKind() || i.IsUintptrKind()
}

func (i *TypeInspector) IsPointerKind() bool {
	return i.Kind() == reflect.Pointer
}

func (i *TypeInspector) IsStructKind() logic.Check {
	return IsStructKind(i.typ)
}

func (i *TypeInspector) IsInterfaceKind() logic.Check {
	return IsInterfaceKind(i.typ)
}

func (i *TypeInspector) IsChanKind() bool {
	return i.Kind() == reflect.Chan
}

func (i *TypeInspector) IsSlice() bool {
	return i.Kind() == reflect.Slice
}

func (i *TypeInspector) IsSliceKind() logic.Check {
	return IsSliceKind(i.typ)
}

func (i *TypeInspector) IsMapKind() bool {
	return i.Kind() == reflect.Map
}

func (i *TypeInspector) IsArrayKind() bool {
	return i.Kind() == reflect.Array
}

func (i *TypeInspector) IsStringKind() bool {
	return i.Kind() == reflect.String
}

func (i *TypeInspector) IsBoolKind() bool {
	return i.Kind() == reflect.Bool
}

func (i *TypeInspector) IsIntKind() bool {
	return i.Kind() == reflect.Int
}

func (i *TypeInspector) IsComplex64Kind() bool {
	return i.Kind() == reflect.Complex64
}

func (i *TypeInspector) IsComplex128() bool {
	return i.Kind() == reflect.Complex128
}

func (i *TypeInspector) IsFloat32Kind() bool {
	return i.Kind() == reflect.Float32
}

func (i *TypeInspector) IsFloat64() bool {
	return i.Kind() == reflect.Float64
}

func (i *TypeInspector) IsInt8Kind() bool {
	return i.Kind() == reflect.Int8
}

func (i *TypeInspector) IsInt16Kind() bool {
	return i.Kind() == reflect.Int16
}

func (i *TypeInspector) IsInt32Kind() bool {
	return i.Kind() == reflect.Int32
}

func (i *TypeInspector) IsInt64Kind() bool {
	return i.Kind() == reflect.Int64
}

func (i *TypeInspector) IsUintKind() bool {
	return i.Kind() == reflect.Uint
}

func (i *TypeInspector) IsUint8Kind() bool {
	return i.Kind() == reflect.Uint8
}

func (i *TypeInspector) IsUint16Kind() bool {
	return i.Kind() == reflect.Uint16
}

func (i *TypeInspector) IsUint32Kind() bool {
	return i.Kind() == reflect.Uint32
}

func (i *TypeInspector) IsUint64Kind() bool {
	return i.Kind() == reflect.Uint64
}

func (i *TypeInspector) IsUintptrKind() bool {
	return i.Kind() == reflect.Uintptr
}

func (i *TypeInspector) IsUnsafePointerKind() bool {
	return i.Kind() == reflect.UnsafePointer
}

func (i *TypeInspector) IsInvalidKind() bool {
	return i.Kind() == reflect.Invalid
}
