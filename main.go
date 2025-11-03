package main

import "log"

type LogLevel = string

const (
	INFO  LogLevel = "INFO"
	DEBUG LogLevel = "DEBUG"
	ERROR LogLevel = "ERROR"
)

type Logger interface {
	SetNext(logger Logger)
	Log(message string, level LogLevel)
}

type InfoLogger struct {
	next Logger
}

func (infologger *InfoLogger) SetNext(logger Logger) {
	infologger.next = logger
}
func (infologger *InfoLogger) Log(message string, level LogLevel) {
	if level != INFO && infologger.next != nil {
		infologger.next.Log(message, level)
	} else {
		log.Printf("[INFO] %s", message)
	}
}

type DebugLogger struct {
	next Logger
}

func (debuglogger *DebugLogger) SetNext(logger Logger) {
	debuglogger.next = logger
}
func (debuglogger *DebugLogger) Log(message string, level LogLevel) {
	if level != DEBUG && debuglogger.next != nil {
		debuglogger.next.Log(message, level)
	} else {
		log.Printf("[DEBUG] %s", message)
	}
}

type ErrorLogger struct {
	next Logger
}

func (errorlogger *ErrorLogger) SetNext(logger Logger) {
	errorlogger.next = logger
}
func (errorlogger *ErrorLogger) Log(message string, level LogLevel) {
	if level != ERROR && errorlogger.next != nil {
		errorlogger.next.Log(message, level)
	} else {
		log.Printf("[ERROR] %s", message)
	}
}

func main() {
	infoLogger := &InfoLogger{}
	debugLogger := &DebugLogger{}
	errorLogger := &ErrorLogger{}

	infoLogger.SetNext(debugLogger)
	debugLogger.SetNext(errorLogger)

	infoLogger.Log("super info", INFO)
	infoLogger.Log("super Debug", DEBUG)
	infoLogger.Log("super Error", ERROR)
}
