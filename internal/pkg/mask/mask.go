package mask

import (
	"reflect"
	"strconv"
	"strings"
)

const (
	tagKey       = "mask"
	maskFill     = "******"
	modeStart    = "start"
	modeEnd      = "end"
	defaultVisib = 4
)

// Apply returns a deep-ish copy of v with every string field tagged
// `mask:"start=N"` or `mask:"end=N"` replaced by its masked form. v must be a
// pointer to a struct; nested structs and pointers to structs are masked
// recursively. Non-addressable or untagged fields are left untouched.
func Apply[T any](v T) T {
	rv := reflect.ValueOf(&v).Elem()
	maskValue(rv)
	return v
}

func maskValue(rv reflect.Value) {
	switch rv.Kind() {
	case reflect.Pointer:
		if !rv.IsNil() {
			maskValue(rv.Elem())
		}
	case reflect.Struct:
		maskStruct(rv)
	}
}

func maskStruct(rv reflect.Value) {
	rt := rv.Type()
	for i := 0; i < rv.NumField(); i++ {
		field := rt.Field(i)
		if !field.IsExported() {
			continue
		}

		fv := rv.Field(i)
		tag, ok := field.Tag.Lookup(tagKey)
		if ok && fv.Kind() == reflect.String && fv.CanSet() {
			fv.SetString(maskString(fv.String(), tag))
			continue
		}

		switch fv.Kind() {
		case reflect.Struct, reflect.Pointer:
			maskValue(fv)
		}
	}
}

// maskString applies the rule encoded in tag to s. "start=N" keeps the first N
// characters then appends a fixed mask; "end=N" prepends the mask then keeps the
// last N characters. An empty or shorter-than-N value is fully masked.
func maskString(s, tag string) string {
	mode, n := parseTag(tag)
	if s == "" {
		return ""
	}
	if len(s) <= n || n <= 0 {
		return maskFill
	}

	switch mode {
	case modeStart:
		return s[:n] + maskFill
	case modeEnd:
		return maskFill + s[len(s)-n:]
	default:
		return maskFill
	}
}

func parseTag(tag string) (mode string, n int) {
	parts := strings.SplitN(tag, "=", 2)
	mode = strings.TrimSpace(parts[0])
	n = defaultVisib
	if len(parts) == 2 {
		if parsed, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			n = parsed
		}
	}
	return mode, n
}
