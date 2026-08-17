package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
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

type OutputMode uint8

const (
	OutputTerminal OutputMode = iota
	OutputPlain
	OutputJournal
)

type Config struct {
	Level      LogLevel
	Writer     io.Writer
	OutputMode OutputMode
}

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

// Logger is a per-instance logger with level filtering.
// Configuration must be completed before the logger is used concurrently.
type Logger struct {
	level      LogLevel
	writer     io.Writer
	outputMode OutputMode
	writeMu    sync.Mutex
}

// New creates a coloured terminal logger writing to sstderr.
func New(level LogLevel) *Logger {
	return NewWithConfig(Config{
		Level:      level,
		Writer:     os.Stderr,
		OutputMode: OutputTerminal,
	})
}

// NewWithConfig creates a logger with explicit output configuration.
func NewWithConfig(config Config) *Logger {
	if config.Writer == nil {
		config.Writer = os.Stderr
	}

	return &Logger{
		level:      config.Level,
		writer:     config.Writer,
		outputMode: config.OutputMode,
	}
}

// log writes a formatted log message if the specified log level is enabled.
func (l *Logger) log(level LogLevel, format string, args ...any) {
	if l.level < level {
		return
	}

	tag := levelTags[level]
	formatted := fmt.Sprintf(format, args...)
	var entry string

	switch l.outputMode {
	case OutputPlain:
		entry = fmt.Sprintf("%s | %s\n", tag.Raw, formatted)
	case OutputJournal:
		entry = fmt.Sprintf("<%d>%s\n", journalPriority(level), formatted)
	default:
		entry = fmt.Sprintf("%s%s%s | %s\n", tag.Colour, tag.Raw, Reset, formatted)
	}

	l.writeMu.Lock()
	defer l.writeMu.Unlock()
	_, _ = io.WriteString(l.writer, entry)
}

func journalPriority(level LogLevel) uint8 {
	switch level {
	case LevelError:
		return 3
	case LevelWarning:
		return 4
	case LevelDebug:
		return 7
	default:
		return 6
	}
}

// shortcut methods

func (l *Logger) Error(format string, args ...any)   { l.log(LevelError, format, args...) }
func (l *Logger) Warning(format string, args ...any) { l.log(LevelWarning, format, args...) }
func (l *Logger) Info(format string, args ...any)    { l.log(LevelInfo, format, args...) }
func (l *Logger) Debug(format string, args ...any)   { l.log(LevelDebug, format, args...) }
func (l *Logger) Print(format string, args ...any)   { l.log(LevelNone, format, args...) }

// shared logger
var shared = New(LevelDebug)

// Default returns the default Logger which is automatically initialised
// with a level of LevelDebug, for convenience.
func Default() *Logger {
	return shared
}

// The shared logger must be configured before it is used concurrently!

func SetLevel(level LogLevel)             { shared.level = level }
func SetWriter(w io.Writer)               { shared.writer = w }
func SetOutputMode(outputMode OutputMode) { shared.outputMode = outputMode }

func Error(format string, args ...any)   { shared.log(LevelError, format, args...) }
func Warning(format string, args ...any) { shared.log(LevelWarning, format, args...) }
func Info(format string, args ...any)    { shared.log(LevelInfo, format, args...) }
func Debug(format string, args ...any)   { shared.log(LevelDebug, format, args...) }
func Print(format string, args ...any)   { shared.log(LevelNone, format, args...) }
