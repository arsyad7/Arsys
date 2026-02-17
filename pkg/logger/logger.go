package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type Logger interface {
	Info(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
	Warn(msg string, keysAndValues ...interface{})
	Debug(msg string, keysAndValues ...interface{})
	Fatal(msg string, keysAndValues ...interface{})
}

type logger struct {
	level  string
	format string
}

type logEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

func New(level, format string) Logger {
	return &logger{
		level:  strings.ToLower(level),
		format: strings.ToLower(format),
	}
}

func (l *logger) log(level, msg string, keysAndValues ...interface{}) {
	// Check if we should log this level
	if !l.shouldLog(level) {
		return
	}

	fields := make(map[string]interface{})
	for i := 0; i < len(keysAndValues); i += 2 {
		if i+1 < len(keysAndValues) {
			key := fmt.Sprintf("%v", keysAndValues[i])
			fields[key] = keysAndValues[i+1]
		}
	}

	if l.format == "json" {
		entry := logEntry{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Level:     strings.ToUpper(level),
			Message:   msg,
			Fields:    fields,
		}
		if len(fields) == 0 {
			entry.Fields = nil
		}
		jsonBytes, _ := json.Marshal(entry)
		fmt.Println(string(jsonBytes))
	} else {
		// Text format
		output := fmt.Sprintf("[%s] %s: %s",
			time.Now().Format("2006-01-02 15:04:05"),
			strings.ToUpper(level),
			msg,
		)
		if len(fields) > 0 {
			fieldsStr := ""
			for k, v := range fields {
				fieldsStr += fmt.Sprintf(" %s=%v", k, v)
			}
			output += fieldsStr
		}
		fmt.Println(output)
	}
}

func (l *logger) shouldLog(level string) bool {
	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
		"fatal": 4,
	}

	configLevel, ok := levels[l.level]
	if !ok {
		configLevel = 1 // default to info
	}

	logLevel, ok := levels[level]
	if !ok {
		return true
	}

	return logLevel >= configLevel
}

func (l *logger) Info(msg string, keysAndValues ...interface{}) {
	l.log("info", msg, keysAndValues...)
}

func (l *logger) Error(msg string, keysAndValues ...interface{}) {
	l.log("error", msg, keysAndValues...)
}

func (l *logger) Warn(msg string, keysAndValues ...interface{}) {
	l.log("warn", msg, keysAndValues...)
}

func (l *logger) Debug(msg string, keysAndValues ...interface{}) {
	l.log("debug", msg, keysAndValues...)
}

func (l *logger) Fatal(msg string, keysAndValues ...interface{}) {
	l.log("fatal", msg, keysAndValues...)
	log.Fatal(msg)
	os.Exit(1)
}
