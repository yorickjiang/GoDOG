package log

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

const (
	timeLayout = "[2006-01-02 15:04:05.000]"

	ansiReset  = "\033[0m"
	ansiGray   = "\033[90m"
	ansiCyan   = "\033[36m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

// Logger writes leveled log lines to an io.Writer (stdout by default).
type Logger struct {
	mu     sync.Mutex
	output io.Writer
	level  Level
	color  bool
}

var logger = New(os.Stdout, LevelInfo)

// Create a Logger that writes to output at the given minimum level.
// Color is enabled automatically when output is a terminal.
func New(output io.Writer, level Level) Logger {
	return Logger{
		output: output,
		level:  level,
		color:  isTerminal(output),
	}
}

// Set the output destination.
func (l *Logger) SetOutput(w io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.output = w
	l.color = isTerminal(w)
}

// Set the minimum level that will be written.
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// The current minimum level.
func (l *Logger) Level() Level {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.level
}

func (l *Logger) Trace(v ...any)                 { l.log(LevelTrace, fmt.Sprint(v...)) }
func (l *Logger) Tracef(format string, v ...any) { l.log(LevelTrace, fmt.Sprintf(format, v...)) }
func (l *Logger) Debug(v ...any)                 { l.log(LevelDebug, fmt.Sprint(v...)) }
func (l *Logger) Debugf(format string, v ...any) { l.log(LevelDebug, fmt.Sprintf(format, v...)) }
func (l *Logger) Info(v ...any)                  { l.log(LevelInfo, fmt.Sprint(v...)) }
func (l *Logger) Infof(format string, v ...any)  { l.log(LevelInfo, fmt.Sprintf(format, v...)) }
func (l *Logger) Warn(v ...any)                  { l.log(LevelWarn, fmt.Sprint(v...)) }
func (l *Logger) Warnf(format string, v ...any)  { l.log(LevelWarn, fmt.Sprintf(format, v...)) }

func (l *Logger) Fatal(v ...any) {
	l.log(LevelFatal, fmt.Sprint(v...))
	os.Exit(1)
}

func (l *Logger) Fatalf(format string, v ...any) {
	l.log(LevelFatal, fmt.Sprintf(format, v...))
	os.Exit(1)
}

func (l *Logger) log(level Level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if level < l.level || l.level == LevelOff || level == LevelOff {
		return
	}

	tag := level.Tag()

	if l.color {
		if c := levelColor(level); c != "" {
			tag = c + tag + ansiReset
		}
	}

	line := time.Now().Format(timeLayout) + " " + tag + " " + msg + "\n"
	_, _ = io.WriteString(l.output, line)
}

// The default package-level logger.
func Default() *Logger {
	return &logger
}

// Set the default logger's output destination.
func SetOutput(w io.Writer) {
	logger.SetOutput(w)
}

// SetLevel sets the default logger's minimum level.
func SetLevel(level Level) {
	logger.SetLevel(level)
}

func Trace(v ...any)                 { logger.Trace(v...) }
func Tracef(format string, v ...any) { logger.Tracef(format, v...) }
func Debug(v ...any)                 { logger.Debug(v...) }
func Debugf(format string, v ...any) { logger.Debugf(format, v...) }
func Info(v ...any)                  { logger.Info(v...) }
func Infof(format string, v ...any)  { logger.Infof(format, v...) }
func Warn(v ...any)                  { logger.Warn(v...) }
func Warnf(format string, v ...any)  { logger.Warnf(format, v...) }
func Fatal(v ...any)                 { logger.Fatal(v...) }
func Fatalf(format string, v ...any) { logger.Fatalf(format, v...) }

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)

	if !ok {
		return false
	}

	fi, err := f.Stat()

	if err != nil {
		return false
	}

	return fi.Mode()&os.ModeCharDevice != 0
}

func levelColor(level Level) string {
	switch level {
	case LevelTrace:
		return ansiGray
	case LevelDebug:
		return ansiCyan
	case LevelInfo:
		return ansiGreen
	case LevelWarn:
		return ansiYellow
	case LevelFatal:
		return ansiRed
	default:
		return ""
	}
}
