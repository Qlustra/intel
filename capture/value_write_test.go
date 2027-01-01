package capture

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/qlustra/intel/inspect"
)

type (
	writeJobs    int
	writeSmall   int8
	writePort    uint16
	writeByte    uint8
	writeAddr    uintptr
	writeRate    float32
	writePath    string
	writeFlag    bool
	writeStrings []string
	writePayload struct{ Name string }
)

func TestValueInterrogatorType(t *testing.T) {
	n := 42
	v, check := Value(&n)
	if !check.OK() {
		t.Fatal(check.Why())
	}
	typ, check := v.Type()
	if !check.OK() || typ == nil || typ.CapturedType() != reflect.TypeFor[int]() {
		t.Fatalf("Type() = (%v, %v), want int", typ, check)
	}

	var nilValue *ValueInterrogator
	for _, bad := range []*ValueInterrogator{
		nilValue,
		{},
		{val: reflect.ValueOf((*int)(nil)), typ: Type[int]()},
		{val: reflect.ValueOf(&n), typ: nil},
		{val: reflect.ValueOf(&n), typ: &TypeInterrogator{}},
		{val: reflect.ValueOf(&n), typ: Type[string]()},
		{val: reflect.ValueOf(&n), typ: &TypeInterrogator{TypeInspector: inspect.CaptureType(reflect.TypeFor[int]()), typ: reflect.TypeFor[string]()}},
	} {
		if got, check := bad.Type(); check.OK() || got != nil {
			t.Fatalf("invalid ValueInterrogator.Type() accepted: (%v, %v)", got, check)
		}
	}
}

func TestValueInterrogatorSet(t *testing.T) {
	t.Run("primitives structs interfaces slices", func(t *testing.T) {
		s := "before"
		vs, _ := Value(&s)
		if check := vs.Set("after"); !check.OK() || s != "after" {
			t.Fatalf("Set(string) = %v, s = %q", check, s)
		}

		p := writePayload{Name: "old"}
		vp, _ := Value(&p)
		if check := vp.Set(writePayload{Name: "new"}); !check.OK() || p.Name != "new" {
			t.Fatalf("Set(struct) = %v, p = %+v", check, p)
		}

		var iface any = 123
		vi, _ := Value(&iface)
		if check := vi.Set("hello"); !check.OK() || iface != "hello" {
			t.Fatalf("Set(interface) = %v, iface = %#v", check, iface)
		}

		var items writeStrings
		vsl, _ := Value(&items)
		if check := vsl.Set([]string{"a", "b"}); !check.OK() || !reflect.DeepEqual(items, writeStrings{"a", "b"}) {
			t.Fatalf("Set(assignable slice) = %v, items = %v", check, items)
		}
	})

	t.Run("nil semantics match Assign", func(t *testing.T) {
		val := 10
		ptr := &val
		vp, _ := Value(&ptr)
		if check := vp.Set(nil); !check.OK() || ptr != nil {
			t.Fatalf("Set(nil) on *int = %v, ptr = %v", check, ptr)
		}

		var iface any = "populated"
		vi, _ := Value(&iface)
		if check := vi.Set(nil); !check.OK() || iface != nil {
			t.Fatalf("Set(nil) on any = %v, iface = %#v", check, iface)
		}

		sl := []string{"x"}
		vsl, _ := Value(&sl)
		if check := vsl.Set(nil); !check.OK() || sl != nil {
			t.Fatalf("Set(nil) on slice = %v, sl = %v", check, sl)
		}

		uptr := unsafe.Pointer(&val)
		vu, _ := Value(&uptr)
		if check := vu.Set(nil); !check.OK() || uptr != nil {
			t.Fatalf("Set(nil) on unsafe.Pointer = %v", check)
		}

		num := 7
		vn, _ := Value(&num)
		if check := vn.Set(nil); check.OK() || check.Code != ValueIsNilCode || num != 7 {
			t.Fatalf("Set(nil) on int = %v, num = %d", check, num)
		}

		// Typed nil pointer into matching pointer vs mismatched pointer.
		var typedNil *int
		ptr = &val
		if check := vp.Set(typedNil); !check.OK() || ptr != nil {
			t.Fatalf("Set((*int)(nil)) on *int = %v, ptr = %v", check, ptr)
		}
		ptr = &val
		var otherNil *string
		if check := vp.Set(otherNil); check.OK() || check.Code != ValueTypeMismatchCode || ptr != &val {
			t.Fatalf("Set((*string)(nil)) on *int = %v, ptr = %v", check, ptr)
		}
	})

	t.Run("rejects conversions and mismatches without mutation", func(t *testing.T) {
		jobs := writeJobs(3)
		vj, _ := Value(&jobs)
		if check := vj.Set(8); check.OK() || check.Code != ValueTypeMismatchCode || jobs != 3 {
			t.Fatalf("Set(int) on defined int = %v, jobs = %d", check, jobs)
		}

		num := 9
		vn, _ := Value(&num)
		if check := vn.Set(int8(1)); check.OK() || check.Code != ValueTypeMismatchCode || num != 9 {
			t.Fatalf("Set(int8) on int = %v, num = %d", check, num)
		}
		if check := vn.Set("nine"); check.OK() || check.Code != ValueTypeMismatchCode || num != 9 {
			t.Fatalf("Set(string) on int = %v, num = %d", check, num)
		}
	})
}

func TestValueInterrogatorSetConvertible(t *testing.T) {
	jobs := writeJobs(1)
	vj, _ := Value(&jobs)
	if check := vj.SetConvertible(4); !check.OK() || jobs != 4 {
		t.Fatalf("SetConvertible(int -> writeJobs) = %v, jobs = %d", check, jobs)
	}

	path := writePath("old")
	vp, _ := Value(&path)
	if check := vp.SetConvertible("/tmp/work"); !check.OK() || path != "/tmp/work" {
		t.Fatalf("SetConvertible(string -> writePath) = %v, path = %q", check, path)
	}

	// Assignable fast-path works too.
	if check := vp.SetConvertible(writePath("/var")); !check.OK() || path != "/var" {
		t.Fatalf("SetConvertible(writePath -> writePath) = %v, path = %q", check, path)
	}

	// Untyped nil on nillable vs non-nillable.
	sl := []int{1}
	vsl, _ := Value(&sl)
	if check := vsl.SetConvertible(nil); !check.OK() || sl != nil {
		t.Fatalf("SetConvertible(nil) on slice = %v", check)
	}
	if check := vj.SetConvertible(nil); check.OK() || check.Code != ValueIsNilCode || jobs != 4 {
		t.Fatalf("SetConvertible(nil) on writeJobs = %v, jobs = %d", check, jobs)
	}

	// Non-convertible rejected without mutating storage.
	if check := vj.SetConvertible("nope"); check.OK() || check.Code != ValueTypeMismatchCode || jobs != 4 {
		t.Fatalf("SetConvertible(string -> writeJobs) = %v, jobs = %d", check, jobs)
	}

	// Slice-to-array conversion: valid length succeeds, short slice fails without panic.
	arr := [3]int{9, 9, 9}
	va, _ := Value(&arr)
	if check := va.SetConvertible([]int{1, 2}); check.OK() || check.Code != ValueTypeMismatchCode || arr != [3]int{9, 9, 9} {
		t.Fatalf("short slice -> [3]int = %v, arr = %v", check, arr)
	}
	if check := va.SetConvertible([]int{1, 2, 3, 4}); !check.OK() || arr != [3]int{1, 2, 3} {
		t.Fatalf("slice -> [3]int = %v, arr = %v", check, arr)
	}

	var arrPtr *[3]int
	vap, _ := Value(&arrPtr)
	if check := vap.SetConvertible([]int{1, 2}); check.OK() || check.Code != ValueTypeMismatchCode || arrPtr != nil {
		t.Fatalf("short slice -> *[3]int = %v, arrPtr = %v", check, arrPtr)
	}
	if check := vap.SetConvertible([]int{4, 5, 6}); !check.OK() || arrPtr == nil || *arrPtr != [3]int{4, 5, 6} {
		t.Fatalf("slice -> *[3]int = %v, arrPtr = %v", check, arrPtr)
	}
}

func TestValueInterrogatorPrimitiveSetters(t *testing.T) {
	t.Run("SetString", func(t *testing.T) {
		s := "a"
		vs, _ := Value(&s)
		if check := vs.SetString("b"); !check.OK() || s != "b" {
			t.Fatalf("SetString(string) = %v, s = %q", check, s)
		}
		p := writePath("a")
		vp, _ := Value(&p)
		if check := vp.SetString("c"); !check.OK() || p != "c" {
			t.Fatalf("SetString(defined string) = %v, p = %q", check, p)
		}
		n := 5
		vn, _ := Value(&n)
		if check := vn.SetString("x"); check.OK() || check.Code != ValueTypeMismatchCode || n != 5 {
			t.Fatalf("SetString(int) = %v, n = %d", check, n)
		}
	})

	t.Run("SetBool", func(t *testing.T) {
		b := false
		vb, _ := Value(&b)
		if check := vb.SetBool(true); !check.OK() || !b {
			t.Fatalf("SetBool(bool) = %v, b = %v", check, b)
		}
		f := writeFlag(true)
		vf, _ := Value(&f)
		if check := vf.SetBool(false); !check.OK() || f != false {
			t.Fatalf("SetBool(defined bool) = %v, f = %v", check, f)
		}
		s := "stay"
		vs, _ := Value(&s)
		if check := vs.SetBool(true); check.OK() || check.Code != ValueTypeMismatchCode || s != "stay" {
			t.Fatalf("SetBool(string) = %v, s = %q", check, s)
		}
	})

	t.Run("SetInt and overflow", func(t *testing.T) {
		jobs := writeJobs(0)
		vj, _ := Value(&jobs)
		if check := vj.SetInt(-12); !check.OK() || jobs != -12 {
			t.Fatalf("SetInt(defined int) = %v, jobs = %d", check, jobs)
		}

		small := writeSmall(10)
		vs, _ := Value(&small)
		if check := vs.SetInt(127); !check.OK() || small != 127 {
			t.Fatalf("SetInt(127 on int8) = %v, small = %d", check, small)
		}
		if check := vs.SetInt(-128); !check.OK() || small != -128 {
			t.Fatalf("SetInt(-128 on int8) = %v, small = %d", check, small)
		}
		if check := vs.SetInt(128); check.OK() || check.Code != ValueOverflowCode || small != -128 {
			t.Fatalf("SetInt(128 on int8) = %v, small = %d", check, small)
		}
		if check := vs.SetInt(-129); check.OK() || check.Code != ValueOverflowCode || small != -128 {
			t.Fatalf("SetInt(-129 on int8) = %v, small = %d", check, small)
		}

		u := uint64(9)
		vu, _ := Value(&u)
		if check := vu.SetInt(1); check.OK() || check.Code != ValueTypeMismatchCode || u != 9 {
			t.Fatalf("SetInt(uint64) = %v, u = %d", check, u)
		}
	})

	t.Run("SetUint and overflow", func(t *testing.T) {
		port := writePort(80)
		vp, _ := Value(&port)
		if check := vp.SetUint(8080); !check.OK() || port != 8080 {
			t.Fatalf("SetUint(defined uint16) = %v, port = %d", check, port)
		}

		addr := writeAddr(0)
		va, _ := Value(&addr)
		if check := va.SetUint(4096); !check.OK() || addr != 4096 {
			t.Fatalf("SetUint(defined uintptr) = %v, addr = %d", check, addr)
		}

		b := writeByte(7)
		vb, _ := Value(&b)
		if check := vb.SetUint(255); !check.OK() || b != 255 {
			t.Fatalf("SetUint(255 on uint8) = %v, b = %d", check, b)
		}
		if check := vb.SetUint(256); check.OK() || check.Code != ValueOverflowCode || b != 255 {
			t.Fatalf("SetUint(256 on uint8) = %v, b = %d", check, b)
		}

		i := int64(3)
		vi, _ := Value(&i)
		if check := vi.SetUint(1); check.OK() || check.Code != ValueTypeMismatchCode || i != 3 {
			t.Fatalf("SetUint(int64) = %v, i = %d", check, i)
		}
	})

	t.Run("SetFloat and overflow", func(t *testing.T) {
		rate := writeRate(1.5)
		vr, _ := Value(&rate)
		if check := vr.SetFloat(2.25); !check.OK() || rate != 2.25 {
			t.Fatalf("SetFloat(defined float32) = %v, rate = %v", check, rate)
		}
		if check := vr.SetFloat(math.MaxFloat64); check.OK() || check.Code != ValueOverflowCode || rate != 2.25 {
			t.Fatalf("SetFloat(MaxFloat64 on float32) = %v, rate = %v", check, rate)
		}

		f64 := 0.0
		vf, _ := Value(&f64)
		if check := vf.SetFloat(math.MaxFloat64); !check.OK() || f64 != math.MaxFloat64 {
			t.Fatalf("SetFloat(MaxFloat64 on float64) = %v, f64 = %v", check, f64)
		}

		n := 5
		vn, _ := Value(&n)
		if check := vn.SetFloat(1.0); check.OK() || check.Code != ValueTypeMismatchCode || n != 5 {
			t.Fatalf("SetFloat(int) = %v, n = %d", check, n)
		}
	})
}

func TestValueInterrogatorWritesRejectInvalidHandles(t *testing.T) {
	type withPrivate struct{ secret int }
	holder := withPrivate{secret: 11}
	secretVal := reflect.ValueOf(&holder).Elem().FieldByName("secret")
	live := 7

	var nilValue *ValueInterrogator
	bad := []*ValueInterrogator{
		nilValue,
		{},
		{val: reflect.ValueOf((*int)(nil)), typ: Type[int]()},
		{val: secretVal.Addr(), typ: Type[int]()},
		{val: reflect.ValueOf(&live), typ: nil},
		{val: reflect.ValueOf(&live), typ: Type[string]()},
	}

	for n, v := range bad {
		if check := v.Set(1); check.OK() {
			t.Fatalf("bad[%d].Set accepted", n)
		}
		if check := v.SetConvertible(1); check.OK() {
			t.Fatalf("bad[%d].SetConvertible accepted", n)
		}
		if check := v.SetString("x"); check.OK() {
			t.Fatalf("bad[%d].SetString accepted", n)
		}
		if check := v.SetBool(true); check.OK() {
			t.Fatalf("bad[%d].SetBool accepted", n)
		}
		if check := v.SetInt(1); check.OK() {
			t.Fatalf("bad[%d].SetInt accepted", n)
		}
		if check := v.SetUint(1); check.OK() {
			t.Fatalf("bad[%d].SetUint accepted", n)
		}
		if check := v.SetFloat(1); check.OK() {
			t.Fatalf("bad[%d].SetFloat accepted", n)
		}
	}

	if holder.secret != 11 || live != 7 {
		t.Fatalf("invalid writes mutated storage: secret=%d live=%d", holder.secret, live)
	}
}
