package envx

import (
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

// Option configures Load, MustLoad, and NewLoader.
type Option func(*options)

// PrecedenceMode controls which source wins when two sources set the same key.
type PrecedenceMode int

const (
	// PrecedenceEnvWins lets environment variables override custom providers.
	PrecedenceEnvWins PrecedenceMode = iota
	// PrecedenceCustomWins lets custom providers override environment variables.
	PrecedenceCustomWins
)

type options struct {
	providers     []Provider
	prefix        string
	precedence    PrecedenceMode
	logger        Logger
	onReload      func(any, any)
	onReloadError func(error)
	validator     func(any) error
	watchPath     string
	watchEvery    time.Duration
	watchErr      error
	configType    reflect.Type
	optionErr     error
}

// WithProvider adds a custom provider. Providers added later override earlier ones.
func WithProvider(p Provider) Option {
	return func(o *options) {
		o.providers = append(o.providers, p)
	}
}

// WithPrefix makes envx read keys prefixed with PREFIX_ (upper-cased).
func WithPrefix(prefix string) Option {
	return func(o *options) {
		o.prefix = strings.ToUpper(prefix)
	}
}

// WithPrecedence chooses whether environment variables or custom providers win.
func WithPrecedence(mode PrecedenceMode) Option {
	return func(o *options) {
		o.precedence = mode
	}
}

// WithOutput sends package logs to w. A nil writer discards all logs.
// The last call between WithOutput and WithLogger wins.
func WithOutput(w io.Writer) Option {
	return func(o *options) {
		o.logger = newWriterLogger(w)
	}
}

// WithLogger sets the package logger. A nil logger discards all logs.
// The last call between WithOutput and WithLogger wins.
func WithLogger(logger Logger) Option {
	return func(o *options) {
		if logger == nil {
			o.logger = noopLogger{}
			return
		}
		o.logger = logger
	}
}

// WithSlog sends package logs to the given slog logger.
// A nil logger discards all logs.
func WithSlog(logger *slog.Logger) Option {
	return func(o *options) {
		if logger == nil {
			o.logger = noopLogger{}
			return
		}
		o.logger = slogAdapter{logger: logger}
	}
}

// WithOnReload registers a callback that runs after a reload changes the config.
//
// T must match the config type used with Load or NewLoader. A mismatch makes
// Load and StartWatching return ErrInvalidOption.
// Callbacks run one at a time in reload order. A panic is recovered and
// reported to the logger and WithOnReloadError.
func WithOnReload[T any](fn func(old *T, new *T)) Option {
	expected := reflect.TypeOf((*T)(nil))
	return func(o *options) {
		if mismatch := optionTypeMismatch(o, "WithOnReload", expected); mismatch != nil {
			return
		}
		o.onReload = func(old any, new any) {
			oCfg, ok1 := old.(*T)
			nCfg, ok2 := new.(*T)
			if ok1 && ok2 {
				fn(oCfg, nCfg)
			}
		}
	}
}

func optionTypeMismatch(o *options, optionName string, expected reflect.Type) error {
	if o.configType == nil || o.configType == expected {
		return nil
	}
	err := fmt.Errorf("%w: %s expects %s, got %s", ErrInvalidOption, optionName, expected, o.configType)
	if o.optionErr == nil {
		o.optionErr = err
	}
	return err
}

// WithOnReloadError registers a callback for reload and watcher errors.
func WithOnReloadError(fn func(error)) Option {
	return func(o *options) {
		o.onReloadError = fn
	}
}

// WithValidator registers a custom validator called after parse succeeds.
//
// T must match the config type used with Load or NewLoader. A mismatch makes
// Load and StartWatching return ErrInvalidOption.
func WithValidator[T any](fn func(*T) error) Option {
	expected := reflect.TypeOf((*T)(nil))
	return func(o *options) {
		if mismatch := optionTypeMismatch(o, "WithValidator", expected); mismatch != nil {
			return
		}
		o.validator = func(cfg any) error {
			c, ok := cfg.(*T)
			if !ok {
				return fmt.Errorf("%w: validator type mismatch", ErrUnsupportedType)
			}
			return fn(c)
		}
	}
}

// WithWatch watches path every interval and reloads the config when content changes.
// StartWatching validates the path and requires interval > 0.
func WithWatch(path string, interval time.Duration) Option {
	return func(o *options) {
		abs, err := filepath.Abs(path)
		o.watchPath = abs
		o.watchEvery = interval
		o.watchErr = err
	}
}

func defaultOptions() *options {
	return &options{
		logger:     noopLogger{},
		precedence: PrecedenceEnvWins,
	}
}
