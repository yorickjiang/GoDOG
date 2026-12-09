package log

import (
	"fmt"
	"strings"
)

// Log level.
type Level uint8

const (
	LevelTrace Level = iota
	LevelDebug
	LevelInfo
	LevelWarn
	LevelFatal
	LevelOff
)

var levelNames = [...]string{
	LevelTrace: "trace",
	LevelDebug: "debug",
	LevelInfo:  "info",
	LevelWarn:  "warn",
	LevelFatal: "fatal",
	LevelOff:   "off",
}

// The bracketed level mark used in log lines, e.g. "[info]".
func (l Level) Tag() string {
	return "[" + levelNames[l] + "]"
}

// Parse a case-insensitive level name.
func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(s) {
	case "trace":
		return LevelTrace, nil
	case "debug":
		return LevelDebug, nil
	case "info":
		return LevelInfo, nil
	case "warn":
		return LevelWarn, nil
	case "fatal":
		return LevelFatal, nil
	case "off":
		return LevelOff, nil
	default:
		return LevelOff, fmt.Errorf("unknown log level %#q", s)
	}
}
