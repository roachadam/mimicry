package profile

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Condition is every Variant field but its lists: a field Variant gains
// and Condition or Variant.Condition misses would let a request take a
// variant measured for other requests, and validation pass two variants
// for the same ones. Names lists each flag by its JSON name.
func TestConditionCoversVariant(t *testing.T) {
	vt, ct := reflect.TypeFor[Variant](), reflect.TypeFor[Condition]()

	var want []string

	for f := range vt.Fields() {
		if f.Name == "Headers" || f.Name == "HTTP1" {
			continue
		}

		want = append(want, f.Name)

		cf, ok := ct.FieldByName(f.Name)
		if !ok || cf.Type != f.Type {
			t.Errorf("Condition lacks Variant.%s %v", f.Name, f.Type)

			continue
		}

		var v Variant

		fv := reflect.ValueOf(&v).Elem().FieldByIndex(f.Index)
		if f.Type.Kind() == reflect.String {
			fv.SetString("x")
		} else {
			fv.SetBool(true)
		}

		c := v.Condition()
		if reflect.ValueOf(c).FieldByIndex(cf.Index).Interface() != fv.Interface() {
			t.Errorf("Variant.Condition drops %s", f.Name)
		}

		if f.Type.Kind() == reflect.Bool {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !slices.Contains(c.Names(), name) {
				t.Errorf("Names %q lacks %s", c.Names(), name)
			}
		}
	}

	var got []string
	for f := range ct.Fields() {
		got = append(got, f.Name)
	}

	slices.Sort(want)
	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("Condition's fields %v, want Variant's but its lists %v", got, want)
	}
}
