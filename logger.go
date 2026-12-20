package envx

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// Logger defines minimal logging used inside the package.
// By default package logs are discarded. Use WithOutput, WithLogger, or WithSlog.
type Logger interface {
	Printf(format string, args ...any)
}

type noopLogger struct{}

func (noopLogger) Printf(string, ...any) {}

type writerLogger struct {
	w io.Writer
}

func (l writerLogger) Printf(format string, args ...any) {
	fmt.Fprintf(l.w, format, args...)
}

func newWriterLogger(w io.Writer) Logger {
	if w == nil {
		return noopLogger{}
	}
	return writerLogger{w: w}
}

type slogAdapter struct {
	logger *slog.Logger
}

func (l slogAdapter) Printf(format string, args ...any) {
	msg := strings.TrimRight(fmt.Sprintf(format, args...), "\n")
	l.logger.Info(msg)
}
