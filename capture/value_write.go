package capture

import (
	"fmt"
	"reflect"

	"github.com/qlustra/intel/logic"
)

// Type returns the captured TypeInterrogator describing the addressed value
// (T, not *T). An invalid or inconsistent ValueInterrogator returns a failed
// check and no handle.
func (v *ValueInterrogator) Type() (*TypeInterrogator, logic.Check) {
	if v == nil || !v.val.IsValid() || v.val.Kind() != reflect.Pointer || v.val.IsNil() ||
		v.typ == nil || v.typ.TypeInspector == nil || v.typ.typ == nil {
		return nil, logic.Nope(ValueIsInvalidCode, "no value was captured")
	}
	targetType := v.val.Type().Elem()
	if v.typ.CapturedType() != targetType || v.typ.typ != targetType {
		return nil, logic.Nope(ValueTypeMismatchCode, "captured value type does not match value")
	}
	return v.typ, logic.Ok()
}

// Set assigns value into the captured storage if value is Go-assignable to the
// captured type, without conversion. Untyped nil succeeds (writing the zero
// value) only when the captured type can hold nil. On failure, storage is left
// untouched.
func (v *ValueInterrogator) Set(value any) logic.Check {
	target, check := v.writableValue()
	if !check.OK() {
		return check
	}
	if value == nil {
		return setUntypedNil(target)
	}
	src := reflect.ValueOf(value)
	got := src.Type()
	want := target.Type()
	if !got.AssignableTo(want) {
		return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("%v is not assignable to %v", got, want))
	}
	target.Set(src)
	return logic.Ok()
}

// SetConvertible assigns value into the captured storage when value is
// Go-assignable or Go-convertible to the captured type (following Go's
// conversion rules). Untyped nil succeeds only when the captured type can hold
// nil. Slice-to-array conversions shorter than the destination array and
// non-convertible values fail without mutating storage.
func (v *ValueInterrogator) SetConvertible(value any) logic.Check {
	target, check := v.writableValue()
	if !check.OK() {
		return check
	}
	if value == nil {
		return setUntypedNil(target)
	}
	src := reflect.ValueOf(value)
	got := src.Type()
	want := target.Type()
	if got.AssignableTo(want) {
		target.Set(src)
		return logic.Ok()
	}
	if !got.ConvertibleTo(want) {
		return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("%v is not convertible to %v", got, want))
	}
	if got.Kind() == reflect.Slice {
		if want.Kind() == reflect.Array && src.Len() < want.Len() {
			return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("slice length %d is shorter than %v", src.Len(), want))
		}
		if want.Kind() == reflect.Pointer && want.Elem().Kind() == reflect.Array && src.Len() < want.Elem().Len() {
			return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("slice length %d is shorter than %v", src.Len(), want.Elem()))
		}
	}
	target.Set(src.Convert(want))
	return logic.Ok()
}

// SetString writes value into captured storage whose underlying kind is String
// (including defined string types). On failure, storage is left untouched.
func (v *ValueInterrogator) SetString(value string) logic.Check {
	target, check := v.writableValue()
	if !check.OK() {
		return check
	}
	if !v.typ.IsStringKind() {
		return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("cannot set string on %v", target.Type()))
	}
	target.SetString(value)
	return logic.Ok()
}

// SetBool writes value into captured storage whose underlying kind is Bool
// (including defined bool types). On failure, storage is left untouched.
func (v *ValueInterrogator) SetBool(value bool) logic.Check {
	target, check := v.writableValue()
	if !check.OK() {
		return check
	}
	if !v.typ.IsBoolKind() {
		return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("cannot set bool on %v", target.Type()))
	}
	target.SetBool(value)
	return logic.Ok()
}

// SetInt writes value into captured storage whose underlying kind is any signed
// integer kind (Int..Int64, including defined types). Fails with
// [ValueOverflowCode] if value overflows the target's bit width; storage is
// left untouched on failure.
func (v *ValueInterrogator) SetInt(value int64) logic.Check {
	target, check := v.writableValue()
	if !check.OK() {
		return check
	}
	if !v.typ.IsSignedIntKind() {
		return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("cannot set signed int on %v", target.Type()))
	}
	if target.OverflowInt(value) {
		return logic.Nope(ValueOverflowCode, fmt.Sprintf("%d overflows %v", value, target.Type()))
	}
	target.SetInt(value)
	return logic.Ok()
}

// SetUint writes value into captured storage whose underlying kind is any
// unsigned integer kind (Uint..Uint64, Uintptr, including defined types). Fails
// with [ValueOverflowCode] if value overflows the target's bit width; storage
// is left untouched on failure.
func (v *ValueInterrogator) SetUint(value uint64) logic.Check {
	target, check := v.writableValue()
	if !check.OK() {
		return check
	}
	if !v.typ.IsUnsignedIntKind() {
		return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("cannot set unsigned int on %v", target.Type()))
	}
	if target.OverflowUint(value) {
		return logic.Nope(ValueOverflowCode, fmt.Sprintf("%d overflows %v", value, target.Type()))
	}
	target.SetUint(value)
	return logic.Ok()
}

// SetFloat writes value into captured storage whose underlying kind is Float32
// or Float64 (including defined float types). Fails with [ValueOverflowCode] if
// value overflows the target's bit width; storage is left untouched on failure.
func (v *ValueInterrogator) SetFloat(value float64) logic.Check {
	target, check := v.writableValue()
	if !check.OK() {
		return check
	}
	if !v.typ.IsFloatKind() {
		return logic.Nope(ValueTypeMismatchCode, fmt.Sprintf("cannot set float on %v", target.Type()))
	}
	if target.OverflowFloat(value) {
		return logic.Nope(ValueOverflowCode, fmt.Sprintf("%g overflows %v", value, target.Type()))
	}
	target.SetFloat(value)
	return logic.Ok()
}

func (v *ValueInterrogator) writableValue() (reflect.Value, logic.Check) {
	if v == nil || !v.val.IsValid() || v.val.Kind() != reflect.Pointer || v.val.IsNil() ||
		!v.val.CanInterface() || !v.val.Elem().CanSet() ||
		v.typ == nil || v.typ.TypeInspector == nil || v.typ.typ == nil {
		return reflect.Value{}, logic.Nope(ValueIsInvalidCode, "no writable value was captured")
	}
	target := v.val.Elem()
	if v.typ.CapturedType() != target.Type() || v.typ.typ != target.Type() {
		return reflect.Value{}, logic.Nope(ValueTypeMismatchCode, "captured value type does not match value")
	}
	return target, logic.Ok()
}

func setUntypedNil(target reflect.Value) logic.Check {
	if !isNillableKind(target.Kind()) {
		return logic.Nope(ValueIsNilCode, fmt.Sprintf("nil is not assignable to %v", target.Type()))
	}
	target.Set(reflect.Zero(target.Type()))
	return logic.Ok()
}

func isNillableKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return true
	default:
		return false
	}
}
