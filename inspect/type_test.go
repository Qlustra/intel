package inspect

import (
	"reflect"
	"testing"
)

type (
	definedBool       bool
	definedString     string
	definedInt        int
	definedInt8       int8
	definedUint16     uint16
	definedUintptr    uintptr
	definedFloat32    float32
	definedComplex128 complex128
	definedPointer    *int
	cyclicPointer     *cyclicPointer
	cyclicPointerA    *cyclicPointerB
	cyclicPointerB    *cyclicPointerA
)

func TestTypeInspectorUnwrap(t *testing.T) {
	for _, tc := range []struct {
		name string
		typ  reflect.Type
		want reflect.Type
	}{
		{"non-pointer", reflect.TypeFor[int](), reflect.TypeFor[int]()},
		{"defined non-pointer", reflect.TypeFor[definedString](), reflect.TypeFor[definedString]()},
		{"single pointer", reflect.TypeFor[*string](), reflect.TypeFor[string]()},
		{"double pointer", reflect.TypeFor[**bool](), reflect.TypeFor[bool]()},
		{"triple pointer", reflect.TypeFor[***definedInt](), reflect.TypeFor[definedInt]()},
		{"defined pointer", reflect.TypeFor[definedPointer](), reflect.TypeFor[int]()},
		{"pointer to defined pointer", reflect.TypeFor[*definedPointer](), reflect.TypeFor[int]()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unwrapped, check := CaptureType(tc.typ).Unwrap()
			if !check.OK() {
				t.Fatalf("Unwrap(%v) failed: %s", tc.typ, check.Why())
			}
			if unwrapped == nil || unwrapped.CapturedType() != tc.want {
				t.Fatalf("Unwrap(%v) = %v, want %v", tc.typ, unwrapped.CapturedType(), tc.want)
			}
		})
	}

	var nilInspector *TypeInspector
	for _, tc := range []struct {
		name      string
		inspector *TypeInspector
		wantCode  string
	}{
		{"nil receiver", nilInspector, string(TypeIsNilCode)},
		{"nil captured type", CaptureType(nil), string(TypeIsNilCode)},
		{"self-cyclic pointer", CaptureType(reflect.TypeFor[cyclicPointer]()), string(TypePointerCycleCode)},
		{"mutually-cyclic pointer", CaptureType(reflect.TypeFor[cyclicPointerA]()), string(TypePointerCycleCode)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, check := tc.inspector.Unwrap()
			if check.OK() || got != nil {
				t.Fatalf("Unwrap(%s) = (%v, %v), want failure", tc.name, got, check)
			}
			if string(check.Code) != tc.wantCode {
				t.Fatalf("Unwrap(%s) code = %q, want %q", tc.name, check.Code, tc.wantCode)
			}
		})
	}
}

func TestTypeInspectorKindAndBitSize(t *testing.T) {
	var nilInspector *TypeInspector
	for _, ins := range []*TypeInspector{nilInspector, CaptureType(nil)} {
		if ins.CapturedType() != nil {
			t.Fatalf("CapturedType() = %v, want nil", ins.CapturedType())
		}
		if ins.Kind() != reflect.Invalid {
			t.Fatalf("Kind() = %v, want Invalid", ins.Kind())
		}
		if !ins.IsInvalidKind() {
			t.Fatal("IsInvalidKind() = false, want true")
		}
		if ins.BitSize() != 0 {
			t.Fatalf("BitSize() = %d, want 0", ins.BitSize())
		}
		if ins.IsSignedIntKind() || ins.IsUnsignedIntKind() || ins.IsFloatKind() || ins.IsComplexKind() ||
			ins.IsBoolKind() || ins.IsStringKind() || ins.IsPointerKind() || ins.IsIntKind() || ins.IsUintKind() {
			t.Fatal("nil/empty inspector matched a concrete kind")
		}
	}

	intBits := reflect.TypeFor[int]().Bits()
	uintBits := reflect.TypeFor[uint]().Bits()
	uintptrBits := reflect.TypeFor[uintptr]().Bits()

	for _, tc := range []struct {
		name     string
		typ      reflect.Type
		kind     reflect.Kind
		bits     int
		signed   bool
		unsigned bool
		float    bool
		complex  bool
		boolK    bool
		stringK  bool
		pointerK bool
	}{
		{"bool", reflect.TypeFor[bool](), reflect.Bool, 0, false, false, false, false, true, false, false},
		{"defined bool", reflect.TypeFor[definedBool](), reflect.Bool, 0, false, false, false, false, true, false, false},
		{"string", reflect.TypeFor[string](), reflect.String, 0, false, false, false, false, false, true, false},
		{"defined string", reflect.TypeFor[definedString](), reflect.String, 0, false, false, false, false, false, true, false},
		{"int", reflect.TypeFor[int](), reflect.Int, intBits, true, false, false, false, false, false, false},
		{"defined int", reflect.TypeFor[definedInt](), reflect.Int, intBits, true, false, false, false, false, false, false},
		{"int8", reflect.TypeFor[int8](), reflect.Int8, 8, true, false, false, false, false, false, false},
		{"defined int8", reflect.TypeFor[definedInt8](), reflect.Int8, 8, true, false, false, false, false, false, false},
		{"int16", reflect.TypeFor[int16](), reflect.Int16, 16, true, false, false, false, false, false, false},
		{"int32", reflect.TypeFor[int32](), reflect.Int32, 32, true, false, false, false, false, false, false},
		{"int64", reflect.TypeFor[int64](), reflect.Int64, 64, true, false, false, false, false, false, false},
		{"uint", reflect.TypeFor[uint](), reflect.Uint, uintBits, false, true, false, false, false, false, false},
		{"uint8", reflect.TypeFor[uint8](), reflect.Uint8, 8, false, true, false, false, false, false, false},
		{"defined uint16", reflect.TypeFor[definedUint16](), reflect.Uint16, 16, false, true, false, false, false, false, false},
		{"uint32", reflect.TypeFor[uint32](), reflect.Uint32, 32, false, true, false, false, false, false, false},
		{"uint64", reflect.TypeFor[uint64](), reflect.Uint64, 64, false, true, false, false, false, false, false},
		{"uintptr", reflect.TypeFor[uintptr](), reflect.Uintptr, uintptrBits, false, true, false, false, false, false, false},
		{"defined uintptr", reflect.TypeFor[definedUintptr](), reflect.Uintptr, uintptrBits, false, true, false, false, false, false, false},
		{"float32", reflect.TypeFor[float32](), reflect.Float32, 32, false, false, true, false, false, false, false},
		{"defined float32", reflect.TypeFor[definedFloat32](), reflect.Float32, 32, false, false, true, false, false, false, false},
		{"float64", reflect.TypeFor[float64](), reflect.Float64, 64, false, false, true, false, false, false, false},
		{"complex64", reflect.TypeFor[complex64](), reflect.Complex64, 64, false, false, false, true, false, false, false},
		{"defined complex128", reflect.TypeFor[definedComplex128](), reflect.Complex128, 128, false, false, false, true, false, false, false},
		{"pointer", reflect.TypeFor[*int](), reflect.Pointer, 0, false, false, false, false, false, false, true},
		{"slice", reflect.TypeFor[[]string](), reflect.Slice, 0, false, false, false, false, false, false, false},
		{"struct", reflect.TypeFor[struct{}](), reflect.Struct, 0, false, false, false, false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ins := CaptureType(tc.typ)
			if got := ins.Kind(); got != tc.kind {
				t.Errorf("Kind() = %v, want %v", got, tc.kind)
			}
			if got := ins.BitSize(); got != tc.bits {
				t.Errorf("BitSize() = %d, want %d", got, tc.bits)
			}
			if got := ins.IsSignedIntKind(); got != tc.signed {
				t.Errorf("IsSignedIntKind() = %v, want %v", got, tc.signed)
			}
			if got := ins.IsUnsignedIntKind(); got != tc.unsigned {
				t.Errorf("IsUnsignedIntKind() = %v, want %v", got, tc.unsigned)
			}
			if got := ins.IsFloatKind(); got != tc.float {
				t.Errorf("IsFloatKind() = %v, want %v", got, tc.float)
			}
			if got := ins.IsComplexKind(); got != tc.complex {
				t.Errorf("IsComplexKind() = %v, want %v", got, tc.complex)
			}
			if got := ins.IsBoolKind(); got != tc.boolK {
				t.Errorf("IsBoolKind() = %v, want %v", got, tc.boolK)
			}
			if got := ins.IsStringKind(); got != tc.stringK {
				t.Errorf("IsStringKind() = %v, want %v", got, tc.stringK)
			}
			if got := ins.IsPointerKind(); got != tc.pointerK {
				t.Errorf("IsPointerKind() = %v, want %v", got, tc.pointerK)
			}
		})
	}
}
