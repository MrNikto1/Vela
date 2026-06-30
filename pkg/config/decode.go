package config

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// decode unmarshals a generic Go value (from YAML/JSON parse trees)
// into a typed struct. It supports:
//   - struct fields via reflection with optional json/yaml tags
//   - nested structs, maps, slices
//   - time.Duration from string (e.g. "30s", "5m")
//   - string, int, int64, float64, bool, []interface{}
func decode(input interface{}, output interface{}) error {
	rv := reflect.ValueOf(output)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return fmt.Errorf("config: output must be a non-nil pointer")
	}
	return decodeValue(input, rv.Elem())
}

func decodeValue(input interface{}, out reflect.Value) error {
	if !out.IsValid() {
		return nil
	}

	// Dereference pointer if needed
	if out.Kind() == reflect.Ptr {
		if out.IsNil() {
			out.Set(reflect.New(out.Type().Elem()))
		}
		return decodeValue(input, out.Elem())
	}

	// If input is nil, leave the zero value
	if input == nil {
		return nil
	}

	switch out.Kind() {
	case reflect.Struct:
		return decodeStruct(input, out)
	case reflect.Map:
		return decodeMap(input, out)
	case reflect.Slice:
		return decodeSlice(input, out)
	case reflect.String:
		return decodeString(input, out)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return decodeInt(input, out)
	case reflect.Float32, reflect.Float64:
		return decodeFloat(input, out)
	case reflect.Bool:
		return decodeBool(input, out)
	default:
		return fmt.Errorf("config: unsupported type %s", out.Kind())
	}
}

func decodeStruct(input interface{}, out reflect.Value) error {
	inputMap, ok := input.(map[string]interface{})
	if !ok {
		return fmt.Errorf("config: expected map for struct, got %T", input)
	}

	t := out.Type()
	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		key := fieldName(field)
		val, ok := inputMap[key]
		if !ok {
			continue
		}
		if err := decodeValue(val, out.Field(i)); err != nil {
			return fmt.Errorf("config: field %q: %w", key, err)
		}
	}
	return nil
}

func decodeMap(input interface{}, out reflect.Value) error {
	inputMap, ok := input.(map[string]interface{})
	if !ok {
		return fmt.Errorf("config: expected map for map type, got %T", input)
	}
	if out.IsNil() {
		out.Set(reflect.MakeMap(out.Type()))
	}
	elemType := out.Type().Elem()
	for k, v := range inputMap {
		elem := reflect.New(elemType).Elem()
		if err := decodeValue(v, elem); err != nil {
			return fmt.Errorf("config: map key %q: %w", k, err)
		}
		out.SetMapIndex(reflect.ValueOf(k), elem)
	}
	return nil
}

func decodeSlice(input interface{}, out reflect.Value) error {
	inputSlice, ok := input.([]interface{})
	if !ok {
		return fmt.Errorf("config: expected slice, got %T", input)
	}
	elemType := out.Type().Elem()
	slice := reflect.MakeSlice(out.Type(), 0, len(inputSlice))
	for i, item := range inputSlice {
		elem := reflect.New(elemType).Elem()
		if err := decodeValue(item, elem); err != nil {
			return fmt.Errorf("config: slice index %d: %w", i, err)
		}
		slice = reflect.Append(slice, elem)
	}
	out.Set(slice)
	return nil
}

func decodeString(input interface{}, out reflect.Value) error {
	s, ok := input.(string)
	if !ok {
		return fmt.Errorf("config: expected string, got %T", input)
	}
	out.SetString(s)
	return nil
}

func decodeInt(input interface{}, out reflect.Value) error {
	// Handle time.Duration (int64 with string parsing)
	if out.Type() == reflect.TypeOf(time.Duration(0)) {
		s, ok := input.(string)
		if !ok {
			return fmt.Errorf("config: expected string for time.Duration, got %T", input)
		}
		d, err := time.ParseDuration(s)
		if err != nil {
			return fmt.Errorf("config: invalid duration %q: %w", s, err)
		}
		out.SetInt(int64(d))
		return nil
	}
	switch n := input.(type) {
	case int:
		out.SetInt(int64(n))
	case float64:
		out.SetInt(int64(n))
	case string:
		i, err := strconv.ParseInt(n, 10, 64)
		if err != nil {
			return fmt.Errorf("config: cannot parse %q as int: %w", n, err)
		}
		out.SetInt(i)
	default:
		return fmt.Errorf("config: expected numeric type for int, got %T", input)
	}
	return nil
}

func decodeFloat(input interface{}, out reflect.Value) error {
	switch n := input.(type) {
	case float64:
		out.SetFloat(n)
	case int:
		out.SetFloat(float64(n))
	case string:
		f, err := strconv.ParseFloat(n, 64)
		if err != nil {
			return fmt.Errorf("config: cannot parse %q as float: %w", n, err)
		}
		out.SetFloat(f)
	default:
		return fmt.Errorf("config: expected numeric type for float, got %T", input)
	}
	return nil
}

func decodeBool(input interface{}, out reflect.Value) error {
	b, ok := input.(bool)
	if !ok {
		return fmt.Errorf("config: expected bool, got %T", input)
	}
	out.SetBool(b)
	return nil
}

// fieldName returns the JSON or YAML tag name for a struct field,
// falling back to the field name with lowercased first letter.
func fieldName(f reflect.StructField) string {
	if tag := f.Tag.Get("yaml"); tag != "" {
		if name := strings.Split(tag, ",")[0]; name != "" {
			return name
		}
	}
	if tag := f.Tag.Get("json"); tag != "" {
		if name := strings.Split(tag, ",")[0]; name != "" {
			return name
		}
	}
	return strings.ToLower(f.Name[:1]) + f.Name[1:]
}
