package response

import "reflect"

// NormalizeNilSlices recursively walks the given value and replaces
// nil slices with empty slices so that JSON marshalling produces "[]"
// instead of "null".
func NormalizeNilSlices(v any) {
	if v == nil {
		return
	}
	normalizeValue(reflect.ValueOf(v))
}

func normalizeValue(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			normalizeValue(v.Elem())
		}

	case reflect.Struct:
		for _, field := range v.Fields() {
			if !field.CanSet() {
				continue
			}
			normalizeValue(field)
		}

	case reflect.Slice:
		if v.IsNil() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		} else {
			for i := 0; i < v.Len(); i++ {
				normalizeValue(v.Index(i))
			}
		}

	case reflect.Map:
		for _, key := range v.MapKeys() {
			elem := v.MapIndex(key)
			if elem.Kind() == reflect.Ptr || elem.Kind() == reflect.Struct {
				normalizeValue(elem)
			}
		}

	case reflect.Interface:
		if !v.IsNil() {
			normalizeValue(v.Elem())
		}
	}
}
