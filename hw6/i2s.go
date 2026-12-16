package main

import (
	"errors"
	"fmt"
	"reflect"
)

func i2s(data, out any) error {
	dst := reflect.ValueOf(out)
	if dst.Kind() != reflect.Ptr || dst.IsNil() {
		return errors.New("out must be a non-nil pointer")
	}
	return fill(reflect.ValueOf(data), dst.Elem())
}

func fill(src, dst reflect.Value) error {
	for src.IsValid() && src.Kind() == reflect.Interface {
		src = src.Elem()
	}
	if !src.IsValid() {
		return errors.New("nil value in data")
	}
	if !dst.CanSet() {
		return errors.New("destination is not settable")
	}

	switch dst.Kind() {
	case reflect.Ptr:
		ptr := reflect.New(dst.Type().Elem())
		if err := fill(src, ptr.Elem()); err != nil {
			return err
		}
		dst.Set(ptr)

	case reflect.Struct:
		if src.Kind() != reflect.Map || src.Type().Key().Kind() != reflect.String {
			return fmt.Errorf("expected object for %s, got %s", dst.Type(), src.Kind())
		}
		// идем по структуре, а не по мапе
		for i := 0; i < dst.NumField(); i++ {
			field := dst.Type().Field(i)
			if !field.IsExported() {
				continue
			}
			key := reflect.ValueOf(field.Name).Convert(src.Type().Key())
			val := src.MapIndex(key)
			if !val.IsValid() {
				continue
			}
			if err := fill(val, dst.Field(i)); err != nil {
				return fmt.Errorf("field %s: %w", field.Name, err)
			}
		}

	case reflect.Slice:
		if src.Kind() != reflect.Slice && src.Kind() != reflect.Array {
			return fmt.Errorf("expected array for %s, got %s", dst.Type(), src.Kind())
		}
		res := reflect.MakeSlice(dst.Type(), src.Len(), src.Len())
		for i := 0; i < src.Len(); i++ {
			if err := fill(src.Index(i), res.Index(i)); err != nil {
				return fmt.Errorf("index %d: %w", i, err)
			}
		}
		dst.Set(res)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var n int64
		switch src.Kind() {
		case reflect.Float32, reflect.Float64:
			f := src.Float()
			if f != float64(int64(f)) {
				return fmt.Errorf("number %v is not an integer", f)
			}
			n = int64(f)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			n = src.Int()
		default:
			return fmt.Errorf("expected number for %s, got %s", dst.Type(), src.Kind())
		}
		if dst.OverflowInt(n) {
			return fmt.Errorf("value %d overflows %s", n, dst.Type())
		}
		dst.SetInt(n)

	case reflect.Float32, reflect.Float64:
		if src.Kind() != reflect.Float32 && src.Kind() != reflect.Float64 {
			return fmt.Errorf("expected number for %s, got %s", dst.Type(), src.Kind())
		}
		dst.SetFloat(src.Float())

	case reflect.String:
		if src.Kind() != reflect.String {
			return fmt.Errorf("expected string, got %s", src.Kind())
		}
		dst.SetString(src.String())

	case reflect.Bool:
		if src.Kind() != reflect.Bool {
			return fmt.Errorf("expected bool, got %s", src.Kind())
		}
		dst.SetBool(src.Bool())

	default:
		return fmt.Errorf("unsupported type %s", dst.Type())
	}
	return nil
}

func main() {
	input := map[string]any{"success": true}

	type ResultInfo struct {
		Success bool
	}

	output := new(ResultInfo)

	err := i2s(input, output)
	if err != nil {
		fmt.Println("ERR =", err)
	} else {
		fmt.Println("OUTPUT =", *output)
	}
}
