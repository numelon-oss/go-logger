package logger

import (
	"fmt"
	"io"
	"os"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Yellow = "\033[33m"
	Green  = "\033[32m"
	Cyan   = "\033[36m"
)

type LogLevel uint8

const (
	LevelNone LogLevel = iota
	LevelError
	LevelWarning
	LevelInfo
	LevelDebug
)

var levelTags = []struct {
	Raw    string
	Colour string
}{
	{"[NONE]", Reset},
	{"[ERROR]", Red},
	{"[WARN]", Yellow},
	{"[INFO]", Green},
	{"[DEBUG]", Cyan},
}

// Logger is a per-instance logger with level filtering
type Logger struct {
	level  LogLevel
	stdout io.Writer
}

// New Creates a new logger instance
func New(level LogLevel) *Logger {
	return &Logger{
		level:  level,
		stdout: os.Stderr,
	}
}

// log writes a formatted log message to the Logger's output stream (stdout)
// if the specified log level is enabled.
func (l *Logger) log(level LogLevel, format string, args ...any) {
	if l.level < level {
		return
	}

	tag := levelTags[level]
	formatted := fmt.Sprintf(format, args...)

	// coloured stdout
	coloured := fmt.Sprintf("%s%s%s | %s\n", tag.Colour, tag.Raw, Reset, formatted)
	_, _ = fmt.Fprint(l.stdout, coloured)
}

// shortcut methods

func (l *Logger) Error(format string, args ...any)   { l.log(LevelError, format, args...) }
func (l *Logger) Warning(format string, args ...any) { l.log(LevelWarning, format, args...) }
func (l *Logger) Info(format string, args ...any)    { l.log(LevelInfo, format, args...) }
func (l *Logger) Debug(format string, args ...any)   { l.log(LevelDebug, format, args...) }
func (l *Logger) Print(format string, args ...any)   { l.log(LevelNone, format, args...) }

// shared logger
var shared = New(LevelDebug)

// Default Returns the default Logger which is automatically initialised
// with a level of LevelDebug, for convenience.
func Default() *Logger {
	return shared
}

func SetLevel(level LogLevel) { shared.level = level }
func SetWriter(w io.Writer)   { shared.stdout = w }

func Error(format string, args ...any)   { shared.log(LevelError, format, args...) }
func Warning(format string, args ...any) { shared.log(LevelWarning, format, args...) }
func Info(format string, args ...any)    { shared.log(LevelInfo, format, args...) }
func Debug(format string, args ...any)   { shared.log(LevelDebug, format, args...) }
func Print(format string, args ...any)   { shared.log(LevelNone, format, args...) }
