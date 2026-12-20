package envx

import (
	"encoding/csv"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func parse(cfg any, values map[string]any, prefix string, logger Logger) error {
	rv := reflect.ValueOf(cfg)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return &Error{Field: "config", Err: fmt.Errorf("%w: target must be a non-nil pointer to a struct", ErrUnsupportedType)}
	}

	v := rv.Elem()
	if v.Kind() != reflect.Struct {
		return &Error{Field: "config", Err: fmt.Errorf("%w: target must point to a struct, got %s", ErrUnsupportedType, v.Kind())}
	}

	if logger == nil {
		logger = defaultOptions().logger
	}

	return parseStruct(v, v.Type(), "", values, prefix, logger)
}

func parseStruct(v reflect.Value, t reflect.Type, path string, values map[string]any, prefix string, logger Logger) error {
	plan, err := planForPath(t, path)
	if err != nil {
		return err
	}
	return parsePlan(v, plan, values, prefix, logger)
}

func parsePlan(v reflect.Value, plan *structPlan, values map[string]any, prefix string, logger Logger) error {
	var errs []error

	for _, fp := range plan.fields {
		fv := v.Field(fp.index)

		switch fp.kind {
		case planNested:
			errs = appendError(errs, parsePlan(fv, fp.plan, values, prefix, logger))

		case planNestedPointer:
			if fv.IsNil() {
				if !planHasValues(fp.plan, prefix, values) {
					if fp.tag.Required {
						errs = append(errs, &Error{Field: withPrefix(prefix, fp.key), Err: ErrRequired})
					}
					continue
				}
				if !fv.CanSet() {
					errs = append(errs, &Error{
						Field: withPrefix(prefix, fp.key),
						Err:   fmt.Errorf("%w: cannot allocate unexported embedded pointer %s", ErrUnsupportedType, fp.field.Name),
					})
					continue
				}
				fv.Set(reflect.New(fp.typ.Elem()))
			}
			errs = appendError(errs, parsePlan(fv.Elem(), fp.plan, values, prefix, logger))

		default:
			if !fv.CanSet() {
				continue
			}
			key := withPrefix(prefix, fp.key)

			val, ok := values[key]
			if !ok || val == nil {
				if fp.tag.Required && requiredMissing(key, fv, values) {
					errs = append(errs, &Error{Field: key, Err: ErrRequired})
				}
				continue
			}

			if fp.tag.Deprecated {
				logDeprecatedKey(logger, key)
			}

			if err := setField(fv, val); err != nil {
				errs = append(errs, &Error{Field: key, Err: fmt.Errorf("%w: %w", ErrParse, err)})
				continue
			}

			if err := validateNativeEnum(key, fv); err != nil {
				errs = appendError(errs, err)
				continue
			}

			if fp.tag.Required && requiredMissing(key, fv, values) {
				errs = append(errs, &Error{Field: key, Err: ErrRequired})
			}
		}
	}
	return joinErrors(errs)
}

func validateRequired(cfg any) error {
	return validateRequiredAgainstValues(cfg, nil, "")
}

func validateRequiredAgainstValues(cfg any, values map[string]any, prefix string) error {
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()
	return checkRequired(v, t, "", values, prefix)
}

func checkRequired(v reflect.Value, t reflect.Type, path string, values map[string]any, prefix string) error {
	plan, err := planForPath(t, path)
	if err != nil {
		return err
	}
	return checkRequiredPlan(v, plan, values, prefix)
}

func checkRequiredPlan(v reflect.Value, plan *structPlan, values map[string]any, prefix string) error {
	var errs []error

	for _, fp := range plan.fields {
		fv := v.Field(fp.index)

		switch fp.kind {
		case planNested:
			errs = appendError(errs, checkRequiredPlan(fv, fp.plan, values, prefix))

		case planNestedPointer:
			if fv.IsNil() {
				if fp.tag.Required {
					errs = append(errs, &Error{Field: withPrefix(prefix, fp.key), Err: ErrRequired})
				}
				continue
			}
			errs = appendError(errs, checkRequiredPlan(fv.Elem(), fp.plan, values, prefix))

		default:
			if fp.tag.Required {
				key := withPrefix(prefix, fp.key)
				if requiredMissing(key, fv, values) {
					errs = append(errs, &Error{Field: key, Err: ErrRequired})
				}
			}
		}
	}
	return joinErrors(errs)
}

func requiredMissing(key string, fv reflect.Value, values map[string]any) bool {
	if values == nil {
		return isZero(fv)
	}

	val, ok := values[key]
	if !ok || val == nil {
		return true
	}

	if isEmptyStringValue(fv) {
		return true
	}

	return false
}

func isEmptyStringValue(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		return isEmptyStringValue(v.Elem())
	}
	return v.Kind() == reflect.String && v.String() == ""
}

func logDeprecatedKey(logger Logger, key string) {
	if logger == nil {
		return
	}
	logger.Printf("envx: deprecated key used: %s\n", key)
}

func isZero(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	return v.IsZero()
}

func setField(fv reflect.Value, val any) error {
	if fv.Kind() == reflect.Pointer {
		if fv.IsNil() {
			fv.Set(reflect.New(fv.Type().Elem()))
		}
		return setField(fv.Elem(), val)
	}

	if handled, err := setFromTextUnmarshaler(fv, val); handled {
		return err
	}

	switch fv.Kind() {
	case reflect.String:
		fv.SetString(fmt.Sprintf("%v", val))

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if fv.Type() == reflect.TypeOf(time.Duration(0)) {
			return setDuration(fv, val)
		}
		return setIntValue(fv, val)

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return setUintValue(fv, val)

	case reflect.Float32, reflect.Float64:
		return setFloatValue(fv, val)

	case reflect.Bool:
		return setBoolValue(fv, val)

	case reflect.Slice:
		items, err := normalizeSliceInput(val)
		if err != nil {
			return err
		}
		slice := reflect.MakeSlice(fv.Type(), len(items), len(items))
		for i, item := range items {
			if err := setField(slice.Index(i), item); err != nil {
				return err
			}
		}
		fv.Set(slice)
		return nil

	default:
		return fmt.Errorf("%w: %s", ErrUnsupportedType, fv.Kind())
	}
	return nil
}

func setDuration(fv reflect.Value, val any) error {
	if text, ok := val.(string); ok {
		d, err := time.ParseDuration(text)
		if err != nil {
			return err
		}
		if fv.OverflowInt(int64(d)) {
			return fmt.Errorf("duration overflow: %v", d)
		}
		fv.SetInt(int64(d))
		return nil
	}
	if _, ok := numericValue(val); !ok {
		return fmt.Errorf("invalid duration type: %T", val)
	}
	return setIntValue(fv, val)
}

const (
	maxInt64AsFloat  = 9223372036854775808.0  // 2^63
	maxUint64AsFloat = 18446744073709551616.0 // 2^64
)

// numericValue returns the reflect.Value when val holds a numeric kind.
func numericValue(val any) (reflect.Value, bool) {
	if val == nil {
		return reflect.Value{}, false
	}
	rv := reflect.ValueOf(val)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return rv, true
	default:
		return reflect.Value{}, false
	}
}

func setIntValue(fv reflect.Value, val any) error {
	if s, ok := val.(string); ok {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		if fv.OverflowInt(n) {
			return fmt.Errorf("invalid int value: %v", val)
		}
		fv.SetInt(n)
		return nil
	}

	rv, ok := numericValue(val)
	if !ok {
		return fmt.Errorf("invalid int value: %v", val)
	}

	var n int64
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n = rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u := rv.Uint()
		if u > math.MaxInt64 {
			return fmt.Errorf("invalid int value: %v", val)
		}
		n = int64(u)
	default: // floats
		f := rv.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Trunc(f) != f || f < math.MinInt64 || f >= maxInt64AsFloat {
			return fmt.Errorf("invalid int value: %v", val)
		}
		n = int64(f)
	}

	if fv.OverflowInt(n) {
		return fmt.Errorf("invalid int value: %v", val)
	}
	fv.SetInt(n)
	return nil
}

func setUintValue(fv reflect.Value, val any) error {
	if s, ok := val.(string); ok {
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return err
		}
		if fv.OverflowUint(n) {
			return fmt.Errorf("invalid uint value: %v", val)
		}
		fv.SetUint(n)
		return nil
	}

	rv, ok := numericValue(val)
	if !ok {
		return fmt.Errorf("invalid uint value: %v", val)
	}

	var n uint64
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i := rv.Int()
		if i < 0 {
			return fmt.Errorf("invalid uint value: %v", val)
		}
		n = uint64(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n = rv.Uint()
	default: // floats
		f := rv.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Trunc(f) != f || f < 0 || f >= maxUint64AsFloat {
			return fmt.Errorf("invalid uint value: %v", val)
		}
		n = uint64(f)
	}

	if fv.OverflowUint(n) {
		return fmt.Errorf("invalid uint value: %v", val)
	}
	fv.SetUint(n)
	return nil
}

func setFloatValue(fv reflect.Value, val any) error {
	if s, ok := val.(string); ok {
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("invalid float value: %v", val)
		}
		if fv.OverflowFloat(f) {
			return fmt.Errorf("invalid float value: %v", val)
		}
		fv.SetFloat(f)
		return nil
	}

	rv, ok := numericValue(val)
	if !ok {
		return fmt.Errorf("invalid float value: %v", val)
	}

	var f float64
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		f = float64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		f = float64(rv.Uint())
	default:
		f = rv.Float()
	}

	if math.IsNaN(f) || math.IsInf(f, 0) {
		return fmt.Errorf("invalid float value: %v", val)
	}
	if fv.OverflowFloat(f) {
		return fmt.Errorf("invalid float value: %v", val)
	}
	fv.SetFloat(f)
	return nil
}

func setBoolValue(fv reflect.Value, val any) error {
	switch v := val.(type) {
	case bool:
		fv.SetBool(v)
	case string:
		b, err := strconv.ParseBool(v)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	default:
		return fmt.Errorf("invalid bool value: %v", val)
	}
	return nil
}

func normalizeSliceInput(val any) ([]any, error) {
	if items, ok := val.([]any); ok {
		return items, nil
	}

	str, ok := val.(string)
	if !ok {
		return nil, fmt.Errorf("unsupported slice source type: %T", val)
	}

	parts := splitCSV(str)
	items := make([]any, len(parts))
	for i, p := range parts {
		items[i] = strings.TrimSpace(p)
	}
	return items, nil
}

func splitCSV(s string) []string {
	r := csv.NewReader(strings.NewReader(s))
	parts, err := r.Read()
	if err != nil {
		return strings.Split(s, ",")
	}
	return parts
}

func fieldKey(path, fieldName, tagName string) string {
	name := toScreamingSnake(fieldName)
	if tagName != "" {
		name = tagName
	}

	if path != "" && tagName != "" && strings.HasPrefix(name, path) {
		return name
	}

	return path + name
}

func withPrefix(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "_" + key
}
