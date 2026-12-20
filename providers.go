package envx

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

type envProvider struct{}

// Env returns a provider that reads environment variables.
func Env() Provider {
	return &envProvider{}
}

func (envProvider) PrefixAware() bool                { return true }
func (envProvider) ignoreUnknownLowercaseKeys() bool { return true }

func (p *envProvider) Values() (map[string]any, error) {
	values := make(map[string]any)
	for _, env := range os.Environ() {
		if i := strings.Index(env, "="); i >= 0 {
			values[env[:i]] = env[i+1:]
		}
	}
	return values, nil
}

type defaultsProvider[T any] struct {
	prefix string
}

func (p *defaultsProvider[T]) PrefixAware() bool       { return true }
func (p *defaultsProvider[T]) skipKeyValidation() bool { return true }

// Defaults returns a provider with the default values declared in envx tags.
func Defaults[T any]() Provider {
	return DefaultsWithPrefix[T]("")
}

// DefaultsWithPrefix returns Defaults with keys prefixed by PREFIX_.
func DefaultsWithPrefix[T any](prefix string) Provider {
	return &defaultsProvider[T]{prefix: strings.ToUpper(prefix)}
}

func (p *defaultsProvider[T]) Values() (map[string]any, error) {
	t, err := resolveStructType[T]()
	if err != nil {
		return nil, err
	}

	plan, err := planFor(t)
	if err != nil {
		return nil, err
	}
	strDefaults := planDefaults(plan)

	values := make(map[string]any)
	for k, v := range strDefaults {
		key := k
		if p.prefix != "" {
			key = p.prefix + "_" + k
		}
		values[key] = v
	}
	return values, nil
}

type fileProvider struct {
	path     string
	optional bool
}

// File returns a provider that reads a JSON or .env file at path.
// A missing file returns an error that wraps ErrProvider.
func File(path string) Provider {
	return newFileProvider(path, false)
}

// FileOptional returns a provider that reads a JSON or .env file at path.
// A missing file is treated as empty.
func FileOptional(path string) Provider {
	return newFileProvider(path, true)
}

func newFileProvider(path string, optional bool) Provider {
	absPath, _ := filepath.Abs(path)
	return &fileProvider{path: absPath, optional: optional}
}

func (p *fileProvider) Values() (map[string]any, error) {
	data, err := os.ReadFile(p.path)
	if err != nil {
		if p.optional && os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("%w: read config file %q: %w", ErrProvider, p.path, err)
	}

	ext := strings.ToLower(filepath.Ext(p.path))
	if ext == ".env" {
		strMap := parseDotEnv(data)
		values := make(map[string]any)
		for k, v := range strMap {
			values[k] = v
		}
		return values, nil
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%w: parse config file %q: %w", ErrProvider, p.path, err)
	}

	values := make(map[string]any)
	flattenMap("", raw, values)
	return values, nil
}

func parseDotEnv(data []byte) map[string]string {
	values := make(map[string]string)
	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		line = trimDotEnvExport(line)

		idx := strings.Index(line, "=")
		if idx == -1 {
			continue
		}

		key := strings.TrimSpace(line[:idx])
		if key == "" {
			continue
		}
		val := strings.TrimSpace(line[idx+1:])

		values[key] = parseDotEnvValue(val)
	}
	return values
}

func trimDotEnvExport(line string) string {
	const prefix = "export"
	if !strings.HasPrefix(line, prefix) || len(line) <= len(prefix) {
		return line
	}
	if line[len(prefix)] != ' ' && line[len(prefix)] != '\t' {
		return line
	}
	return strings.TrimSpace(line[len(prefix):])
}

func parseDotEnvValue(val string) string {
	if len(val) > 0 && (val[0] == '"' || val[0] == '\'') {
		quote := val[0]
		if end := strings.IndexByte(val[1:], quote); end >= 0 {
			return val[1 : 1+end]
		}
		return val
	}

	for i := 0; i < len(val); i++ {
		if val[i] == '#' && (i == 0 || val[i-1] == ' ' || val[i-1] == '\t') {
			return strings.TrimSpace(val[:i])
		}
	}
	return val
}

func flattenMap(prefix string, m map[string]any, out map[string]any) {
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "_" + key
		}

		switch val := v.(type) {
		case map[string]any:
			flattenMap(key, val, out)
		case []any:
			out[key] = val
		default:
			out[key] = val
		}
	}
}

type mapProvider struct {
	values map[string]string
}

// Map returns a provider backed by values. Keys follow the same case-sensitive
// naming rules as all providers. With WithPrefix, unprefixed keys are automatically
// prefixed unless an already-prefixed key is present.
func Map(values map[string]string) Provider {
	return &mapProvider{values: values}
}

func (mapProvider) PrefixAware() bool { return false }

func (p *mapProvider) Values() (map[string]any, error) {
	values := make(map[string]any)
	for k, v := range p.values {
		values[k] = v
	}
	return values, nil
}

// ============================================================================

func resolveStructType[T any]() (reflect.Type, error) {
	t := reflect.TypeOf((*T)(nil)).Elem()
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t == nil || t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("%w: configuration type must be a struct", ErrUnsupportedType)
	}

	return t, nil
}

func toScreamingSnake(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && r >= 'A' && r <= 'Z' {
			prev := runes[i-1]
			if prev >= 'a' && prev <= 'z' {
				b.WriteByte('_')
			} else if i+1 < len(runes) {
				next := runes[i+1]
				if next >= 'a' && next <= 'z' {
					b.WriteByte('_')
				}
			}
		}
		b.WriteRune(r)
	}
	return strings.ToUpper(b.String())
}
