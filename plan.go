package envx

import (
	"fmt"
	"reflect"
	"sync"
)

type planKind uint8

const (
	planLeaf planKind = iota
	planNested
	planNestedPointer
)

type fieldPlan struct {
	index  int
	field  reflect.StructField
	tag    envxTag
	kind   planKind
	key    string
	typ    reflect.Type
	plan   *structPlan
	secret bool
}

type structPlan struct {
	fields []*fieldPlan
}

type planEntry struct {
	plan *structPlan
	err  error
}

var planCache sync.Map // map[reflect.Type]planEntry

// planFor returns the cached field plan for the root struct type t.
func planFor(t reflect.Type) (*structPlan, error) {
	if entry, ok := planCache.Load(t); ok {
		e := entry.(planEntry)
		return e.plan, e.err
	}

	plan, err := buildPlan(t, "", map[reflect.Type]bool{})
	actual, _ := planCache.LoadOrStore(t, planEntry{plan: plan, err: err})
	e := actual.(planEntry)
	return e.plan, e.err
}

func planForPath(t reflect.Type, path string) (*structPlan, error) {
	if path == "" {
		return planFor(t)
	}
	return buildPlan(t, path, map[reflect.Type]bool{})
}

func buildPlan(t reflect.Type, path string, stack map[reflect.Type]bool) (*structPlan, error) {
	if stack[t] {
		return nil, fmt.Errorf("%w: recursive struct type %s", ErrUnsupportedType, t)
	}
	stack[t] = true
	defer delete(stack, t)

	plan := &structPlan{}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() && !field.Anonymous {
			continue
		}

		tag := parseEnvxTag(field.Tag.Get("envx"))
		if tag.Skip {
			continue
		}
		if tag.Name != "" && !isScreamingSnake(tag.Name) {
			return nil, &Error{
				Field: field.Name,
				Err:   fmt.Errorf("%w: name %q must be SCREAMING_SNAKE_CASE", ErrInvalidTag, tag.Name),
			}
		}

		fp := &fieldPlan{
			index:  i,
			field:  field,
			tag:    tag,
			key:    fieldKey(path, field.Name, tag.Name),
			typ:    field.Type,
			secret: isSecret(field, tag),
		}

		switch {
		case isNestedStruct(field.Type):
			children, err := buildPlan(field.Type, nestedFieldPath(path, field, tag), stack)
			if err != nil {
				return nil, err
			}
			fp.kind = planNested
			fp.plan = children

		case isNestedStructPointer(field.Type):
			children, err := buildPlan(field.Type.Elem(), nestedFieldPath(path, field, tag), stack)
			if err != nil {
				return nil, err
			}
			fp.kind = planNestedPointer
			fp.plan = children

		default:
			fp.kind = planLeaf
		}

		plan.fields = append(plan.fields, fp)
	}
	return plan, nil
}

func planDefaults(plan *structPlan) map[string]string {
	values := make(map[string]string)
	collectPlanDefaults(plan, values)
	return values
}

func collectPlanDefaults(plan *structPlan, values map[string]string) {
	for _, fp := range plan.fields {
		switch fp.kind {
		case planNested, planNestedPointer:
			collectPlanDefaults(fp.plan, values)
		default:
			if fp.tag.HasDefault {
				values[fp.key] = fp.tag.Default
			}
		}
	}
}

// planHasValues reports whether values contains a non-nil key for any leaf
// field in the plan.
func planHasValues(plan *structPlan, prefix string, values map[string]any) bool {
	for _, fp := range plan.fields {
		switch fp.kind {
		case planNested, planNestedPointer:
			if planHasValues(fp.plan, prefix, values) {
				return true
			}
		default:
			key := withPrefix(prefix, fp.key)
			if v, ok := values[key]; ok && v != nil {
				return true
			}
		}
	}
	return false
}
