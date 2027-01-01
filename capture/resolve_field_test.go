package capture

import (
	"reflect"
	"strings"
	"testing"

	"github.com/qlustra/intel/inspect"
	"github.com/qlustra/intel/logic"
)

type resolveEmbedded struct{ Promoted int }
type resolveChild struct{ Value int }

func (c *resolveChild) Increase() int { c.Value++; return c.Value }

type resolveRoot struct {
	Ignored string
	resolveEmbedded
	Child   resolveChild
	Ptr     *resolveChild
	private int
}
type resolveOther resolveRoot
type resolveAlias = resolveRoot
type resolveRootPointer *resolveRoot

func TestResolveFieldLiveAndPaths(t *testing.T) {
	a, b := &resolveRoot{}, &resolveRoot{}
	root := Type[resolveRoot]()
	for _, obj := range []*resolveRoot{a, b} {
		field, check := ResolveField(obj, root, []int{1, 0})
		if !check.OK() {
			t.Fatal(check)
		}
		address, check := field.Address()
		if !check.OK() {
			t.Fatal(check)
		}
		*address.(*int) = 7
	}
	a.Promoted = 8
	if b.Promoted != 7 {
		t.Fatal("instances not isolated")
	}
	field, check := ResolveField(a, root, []int{2})
	if !check.OK() {
		t.Fatal(check)
	}
	child, check := field.AsStruct()
	if !check.OK() {
		t.Fatal(check)
	}
	result, check := child.Invoke[interface{ Increase() int }, int]("Increase", func(v interface{ Increase() int }) (int, logic.Check) { return v.Increase(), logic.Ok() })
	if !check.OK() || result != 1 || a.Child.Value != 1 || b.Child.Value != 0 {
		t.Fatalf("invoke: %v %v", result, check)
	}
	p := &resolveChild{Value: 9}
	a.Ptr = p
	field, check = ResolveField(a, root, []int{3})
	if !check.OK() {
		t.Fatal(check)
	}
	address, check := field.Address()
	if !check.OK() || address.(**resolveChild) != &a.Ptr || *address.(**resolveChild) != p {
		t.Fatal("terminal pointer identity")
	}
	field, check = ResolveField(a, root, []int{3, 0})
	if !check.OK() {
		t.Fatal(check)
	}
	address, check = field.Address()
	if !check.OK() || address.(*int) != &p.Value {
		t.Fatal("pointer intermediate identity")
	}
	a.Ptr = nil
	field, check = ResolveField(a, root, []int{3})
	if !check.OK() {
		t.Fatal(check)
	}
	address, check = field.Address()
	if !check.OK() || address.(**resolveChild) != &a.Ptr || *address.(**resolveChild) != nil {
		t.Fatal("nil terminal pointer slot was not preserved")
	}
	if _, check = ResolveField(a, root, []int{3, 0}); check.OK() || a.Ptr != nil {
		t.Fatal("nil pointer followed or allocated")
	}
	var alias resolveAlias
	if _, check = ResolveField(&alias, root, []int{2, 0}); !check.OK() {
		t.Fatal(check)
	}
	var namedPointer resolveRootPointer = a
	if _, check = ResolveField(namedPointer, root, []int{2, 0}); !check.OK() {
		t.Fatal("pointer carrier name must not change root element identity", check)
	}
}

func TestResolveFieldFailures(t *testing.T) {
	root := Type[resolveRoot]()
	var nilRoot *resolveRoot
	obj := &resolveRoot{}
	for _, instance := range []any{nil, nilRoot, resolveRoot{}, &obj, &resolveOther{}, 3, new(int)} {
		if field, check := ResolveField(instance, root, []int{-1}); check.OK() || field != nil || !strings.Contains(check.Why(), "root type") {
			t.Fatalf("root %T: %v", instance, check)
		}
	}
	for _, expected := range []*TypeInterrogator{nil, {}, TypeReflection(nil), Type[*resolveRoot](), Type[int](), {TypeInspector: inspect.CaptureType(reflect.TypeFor[resolveRoot]())}, {TypeInspector: inspect.CaptureType(reflect.TypeFor[int]()), typ: reflect.TypeFor[resolveRoot]()}} {
		if field, check := ResolveField(obj, expected, []int{0}); check.OK() || field != nil {
			t.Fatalf("bad metadata: %v", check)
		}
	}
	for _, path := range [][]int{nil, {}, {-1}, {99}, {0, 0}, {2, -1}, {2, 99}, {4}} {
		before := append([]int(nil), path...)
		if field, check := ResolveField(obj, root, path); check.OK() || field != nil {
			t.Fatalf("path %v: %v", path, check)
		}
		if !reflect.DeepEqual(before, append([]int(nil), path...)) {
			t.Fatal("path modified")
		}
	}
}

func TestResolveFieldTypePaths(t *testing.T) {
	type deepRoot struct {
		resolveRoot
		DoublePtr **resolveChild
	}

	root := Type[resolveRoot]()
	for _, tc := range []struct {
		name      string
		root      *TypeInterrogator
		index     []int
		wantType  reflect.Type
		wantNames []string
	}{
		{"direct field", root, []int{0}, reflect.TypeFor[string](), []string{"Ignored"}},
		{"embedded promoted field", root, []int{1, 0}, reflect.TypeFor[int](), []string{"resolveEmbedded", "Promoted"}},
		{"nested struct field", root, []int{2, 0}, reflect.TypeFor[int](), []string{"Child", "Value"}},
		{"terminal pointer preserved", root, []int{3}, reflect.TypeFor[*resolveChild](), []string{"Ptr"}},
		{"intermediate pointer dereferenced", root, []int{3, 0}, reflect.TypeFor[int](), []string{"Ptr", "Value"}},
		{"unexported field resolved statically", root, []int{4}, reflect.TypeFor[int](), []string{"private"}},
		{"multi-level embedded and pointer", Type[deepRoot](), []int{0, 3, 0}, reflect.TypeFor[int](), []string{"resolveRoot", "Ptr", "Value"}},
		{"terminal double pointer preserved", Type[deepRoot](), []int{1}, reflect.TypeFor[**resolveChild](), []string{"DoublePtr"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]int(nil), tc.index...)
			resolved, check := ResolveFieldType(tc.root, tc.index)
			if !check.OK() {
				t.Fatalf("ResolveFieldType(%v) failed: %s", tc.index, check.Why())
			}
			if resolved.Type == nil || resolved.Type.CapturedType() != tc.wantType {
				t.Fatalf("Type = %v, want %v", resolved.Type, tc.wantType)
			}
			if !reflect.DeepEqual(resolved.Names, tc.wantNames) {
				t.Fatalf("Names = %v, want %v", resolved.Names, tc.wantNames)
			}
			if !reflect.DeepEqual(tc.index, before) {
				t.Fatal("index modified")
			}
		})
	}
}

func TestResolveFieldTypeFailures(t *testing.T) {
	type doublePtrRoot struct {
		DoublePtr **resolveChild
	}

	for _, badRoot := range []*TypeInterrogator{
		nil,
		{},
		TypeReflection(nil),
		Type[*resolveRoot](),
		Type[int](),
		{TypeInspector: inspect.CaptureType(reflect.TypeFor[resolveRoot]())},
		{TypeInspector: inspect.CaptureType(reflect.TypeFor[int]()), typ: reflect.TypeFor[resolveRoot]()},
	} {
		resolved, check := ResolveFieldType(badRoot, []int{0})
		if check.OK() || check.Code != ValueTypeMismatchCode || resolved.Type != nil || resolved.Names != nil {
			t.Fatalf("bad root %v: got (%v, %v)", badRoot, resolved, check)
		}
	}

	root := Type[resolveRoot]()
	for _, path := range [][]int{nil, {}, {-1}, {99}, {0, 0}, {2, -1}, {2, 99}, {3, 0, 0}} {
		before := append([]int(nil), path...)
		resolved, check := ResolveFieldType(root, path)
		if check.OK() || check.Code != FieldPathInvalidCode || resolved.Type != nil || resolved.Names != nil {
			t.Fatalf("bad path %v: got (%v, %v)", path, resolved, check)
		}
		if !reflect.DeepEqual(before, append([]int(nil), path...)) {
			t.Fatal("path modified")
		}
	}

	// Double-pointer intermediate is not valid Go field-index traversal.
	if resolved, check := ResolveFieldType(Type[doublePtrRoot](), []int{0, 0}); check.OK() || check.Code != FieldPathInvalidCode || resolved.Type != nil {
		t.Fatalf("double pointer intermediate accepted: (%v, %v)", resolved, check)
	}
}
