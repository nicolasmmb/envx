package envx

import (
	"reflect"
	"strconv"
	"strings"
)

type envxTag struct {
	Name       string
	Required   bool
	Secret     bool
	Deprecated bool
	Default    string
	HasDefault bool
	Skip       bool
}

func parseEnvxTag(raw string) envxTag {
	tag := envxTag{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return tag
	}
	if raw == "-" {
		tag.Skip = true
		return tag
	}

	parts := splitEnvxTagParts(raw)
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if part == "-" {
			tag.Skip = true
			continue
		}

		key, val, ok := strings.Cut(part, "=")
		if !ok {
			switch strings.ToLower(part) {
			case "required":
				tag.Required = true
			case "secret":
				tag.Secret = true
			case "deprecated":
				tag.Deprecated = true
			}
			continue
		}

		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		val = unquoteEnvxTagValue(val)
		switch key {
		case "name":
			tag.Name = val
		case "required":
			if parsed, ok := parseEnvxBool(val); ok {
				tag.Required = parsed
			}
		case "secret":
			if parsed, ok := parseEnvxBool(val); ok {
				tag.Secret = parsed
			}
		case "deprecated":
			if parsed, ok := parseEnvxBool(val); ok {
				tag.Deprecated = parsed
			}
		case "default":
			tag.Default = val
			tag.HasDefault = true
		}
	}

	return tag
}

// isScreamingSnake reports whether s is SCREAMING_SNAKE_CASE:
// uppercase letters and digits, separated by single underscores, starting
// with an uppercase letter and not ending with an underscore.
func isScreamingSnake(s string) bool {
	if s == "" || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	prevUnderscore := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			prevUnderscore = false
		case c == '_':
			if prevUnderscore {
				return false
			}
			prevUnderscore = true
		default:
			return false
		}
	}
	return !prevUnderscore
}

// nestedFieldPath returns the path prefix for a nested field. Anonymous
// embedded structs promote their fields to the parent path unless the field
// has an explicit name tag.
func nestedFieldPath(path string, field reflect.StructField, tag envxTag) string {
	name := tag.Name
	if name == "" {
		if field.Anonymous {
			return path
		}
		name = toScreamingSnake(field.Name)
	}
	return path + name + "_"
}

func parseEnvxBool(val string) (bool, bool) {
	parsed, err := strconv.ParseBool(val)
	if err != nil {
		return false, false
	}
	return parsed, true
}

func unquoteEnvxTagValue(val string) string {
	if len(val) < 2 {
		return val
	}
	if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
		return val[1 : len(val)-1]
	}
	return val
}

func splitEnvxTagParts(raw string) []string {
	var parts []string
	var buf strings.Builder
	var quote rune

	for _, r := range raw {
		switch r {
		case ',':
			if quote == 0 {
				parts = append(parts, buf.String())
				buf.Reset()
				continue
			}
		case '"', '\'':
			if quote == 0 {
				quote = r
			} else if quote == r {
				quote = 0
			}
		}
		buf.WriteRune(r)
	}

	if buf.Len() > 0 || raw != "" {
		parts = append(parts, buf.String())
	}

	return parts
}
