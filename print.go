package envx

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
)

var secretMarkers = []string{"SECRET", "PASSWORD", "TOKEN", "KEY"}

// Print writes cfg to stdout with secret values masked. A field is masked when
// secret=true or when its name contains SECRET, PASSWORD, TOKEN, or KEY.
func Print[T any](cfg *T) {
	PrintTo(os.Stdout, cfg)
}

// PrintTo writes cfg to w with secret values masked. A nil w writes to stdout.
// A nil cfg prints "<nil>".
func PrintTo[T any](w io.Writer, cfg *T) {
	if w == nil {
		w = os.Stdout
	}

	if cfg == nil {
		fmt.Fprintln(w, "Configuration:")
		fmt.Fprintln(w, strings.Repeat("─", 50))
		fmt.Fprintln(w, "<nil>")
		fmt.Fprintln(w, strings.Repeat("─", 50))
		return
	}

	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()

	fmt.Fprintln(w, "Configuration:")
	fmt.Fprintln(w, strings.Repeat("─", 50))
	printStruct(w, v, t, "")
	fmt.Fprintln(w, strings.Repeat("─", 50))
}

func printStruct(w io.Writer, v reflect.Value, t reflect.Type, indent string) {
	plan, err := planFor(t)
	if err != nil {
		fmt.Fprintf(w, "%s<invalid config: %v>\n", indent, err)
		return
	}
	printPlan(w, v, plan, indent)
}

func printPlan(w io.Writer, v reflect.Value, plan *structPlan, indent string) {
	for _, fp := range plan.fields {
		fv := v.Field(fp.index)

		switch fp.kind {
		case planNested:
			if fp.field.Anonymous && fp.tag.Name == "" {
				printPlan(w, fv, fp.plan, indent)
				continue
			}
			fmt.Fprintf(w, "%s%s:\n", indent, fp.field.Name)
			printPlan(w, fv, fp.plan, indent+"  ")

		case planNestedPointer:
			if fp.field.Anonymous && fp.tag.Name == "" {
				if fv.IsNil() {
					fmt.Fprintf(w, "%s<nil>\n", indent)
					continue
				}
				printPlan(w, fv.Elem(), fp.plan, indent)
				continue
			}
			fmt.Fprintf(w, "%s%s:\n", indent, fp.field.Name)
			if fv.IsNil() {
				fmt.Fprintf(w, "%s  <nil>\n", indent)
				continue
			}
			printPlan(w, fv.Elem(), fp.plan, indent+"  ")

		default:
			name := toScreamingSnake(fp.field.Name)
			if fp.tag.Name != "" {
				name = fp.tag.Name
			}
			val := fmt.Sprintf("%v", fv.Interface())
			if fp.secret && len(val) > 0 {
				val = maskSecretValue(val)
			}
			fmt.Fprintf(w, "%s%-25s = %s\n", indent, name, val)
		}
	}
}

func maskSecretValue(val string) string {
	if len(val) <= 8 {
		return "***"
	}
	return val[:3] + "***" + val[len(val)-3:]
}

func isSecret(field reflect.StructField, tag envxTag) bool {
	if tag.Secret {
		return true
	}
	upper := strings.ToUpper(field.Name)
	return containsAny(upper, secretMarkers)
}

func containsAny(s string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(s, marker) {
			return true
		}
	}
	return false
}
