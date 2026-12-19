package envx

import (
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"time"
)

type Option func(*options)

type PrecedenceMode int

const (
	PrecedenceEnvWins PrecedenceMode = iota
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
}

func WithProvider(p Provider) Option {
	return func(o *options) {
		o.providers = append(o.providers, p)
	}
}

func WithPrefix(prefix string) Option {
	return func(o *options) {
		o.prefix = strings.ToUpper(prefix)
	}
}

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

func WithOnReload[T any](fn func(old *T, new *T)) Option {
	return func(o *options) {
		o.onReload = func(old any, new any) {
			oCfg, ok1 := old.(*T)
			nCfg, ok2 := new.(*T)
			if ok1 && ok2 {
				fn(oCfg, nCfg)
			}
		}
	}
}

func WithOnReloadError(fn func(error)) Option {
	return func(o *options) {
		o.onReloadError = fn
	}
}

func WithValidator[T any](fn func(*T) error) Option {
	return func(o *options) {
		o.validator = func(cfg any) error {
			c, ok := cfg.(*T)
			if !ok {
				return fmt.Errorf("%w: validator type mismatch", ErrUnsupportedType)
			}
			return fn(c)
		}
	}
}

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
