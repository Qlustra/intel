package capture

import (
	"reflect"
	"testing"

	"github.com/qlustra/intel/inspect"
)

func TestTypeOf(t *testing.T) {
	type dynamicValue struct{}
	var value any = dynamicValue{}
	captured, check := TypeOf(value)
	if !check.OK() {
		t.Fatal(check.Why())
	}
	if got := captured.CapturedType(); got != reflect.TypeFor[dynamicValue]() {
		t.Fatalf("TypeOf(interface value) = %v, want %v", got, reflect.TypeFor[dynamicValue]())
	}

	var typedNil *dynamicValue
	captured, check = TypeOf(typedNil)
	if !check.OK() {
		t.Fatal(check.Why())
	}
	if got := captured.CapturedType(); got != reflect.TypeFor[*dynamicValue]() {
		t.Fatalf("TypeOf(typed nil) = %v, want %v", got, reflect.TypeFor[*dynamicValue]())
	}

	if got, check := TypeOf(nil); got != nil || check.OK() {
		t.Fatalf("TypeOf(untyped nil) = %v, %v; want failure", got, check)
	}
}

func TestTypeInterrogatorUnwrap(t *testing.T) {
	type definedPtr *string
	type cyclicPtr *cyclicPtr

	for _, tc := range []struct {
		name string
		in   *TypeInterrogator
		want reflect.Type
	}{
		{"non-pointer", Type[int](), reflect.TypeFor[int]()},
		{"single pointer", Type[*int](), reflect.TypeFor[int]()},
		{"double pointer", Type[**bool](), reflect.TypeFor[bool]()},
		{"defined pointer", Type[definedPtr](), reflect.TypeFor[string]()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, check := tc.in.Unwrap()
			if !check.OK() {
				t.Fatalf("Unwrap() failed: %s", check.Why())
			}
			if got == nil || got.CapturedType() != tc.want || got.typ != tc.want {
				t.Fatalf("Unwrap() = %v, want %v", got, tc.want)
			}
		})
	}

	var nilInterrogator *TypeInterrogator
	for _, tc := range []struct {
		name     string
		in       *TypeInterrogator
		wantCode string
	}{
		{"nil receiver", nilInterrogator, string(inspect.TypeIsNilCode)},
		{"zero receiver", &TypeInterrogator{}, string(inspect.TypeIsNilCode)},
		{"nil captured type", TypeReflection(nil), string(inspect.TypeIsNilCode)},
		{"mismatched metadata", &TypeInterrogator{TypeInspector: inspect.CaptureType(reflect.TypeFor[int]()), typ: reflect.TypeFor[string]()}, string(ValueTypeMismatchCode)},
		{"cyclic pointer", Type[cyclicPtr](), string(inspect.TypePointerCycleCode)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, check := tc.in.Unwrap()
			if check.OK() || got != nil {
				t.Fatalf("Unwrap(%s) = (%v, %v), want failure", tc.name, got, check)
			}
			if string(check.Code) != tc.wantCode {
				t.Fatalf("Unwrap(%s) code = %q, want %q", tc.name, check.Code, tc.wantCode)
			}
		})
	}
}
