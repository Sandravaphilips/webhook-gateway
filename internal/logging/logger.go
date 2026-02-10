package logging

import "log"

type Logger struct{}

func NewLogger() *Logger {
	return &Logger{}
}

func (l *Logger) Info(event string, fields map[string]any) {
	l.log("info", event, fields)
}

func (l *Logger) Warn(event string, fields map[string]any) {
	l.log("warn", event, fields)
}

func (l *Logger) Error(event string, fields map[string]any) {
	l.log("error", event, fields)
}

func (l *Logger) log(level, event string, fields map[string]any) {
	fields["event"] = event
	fields["level"] = level

	log.Printf("[%s] %s: %v\n", level, event, fields)
}
