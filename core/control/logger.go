// Package control: lightweight structured logger for the agent.
// Keeps API minimal so you can swap implementations later.
package control

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	l *log.Logger
}

func NewLogger() *Logger {
	return &Logger{
		l: log.New(os.Stdout, "", 0), // no default prefix; we add our own
	}
}

func (lg *Logger) log(level string, msg string, kv ...interface{}) {
	ts := time.Now().Format(time.RFC3339Nano)
	if len(kv)%2 != 0 {
		kv = append(kv, "(odd_kv)")
	}
	attrs := ""
	for i := 0; i < len(kv); i += 2 {
		attrs += fmt.Sprintf(" %v=%v", kv[i], kv[i+1])
	}
	lg.l.Printf("%s level=%s msg=%q%s", ts, level, msg, attrs)
}

func (lg *Logger) Info(msg string, kv ...interface{})  { lg.log("INFO", msg, kv...) }
func (lg *Logger) Warn(msg string, kv ...interface{})  { lg.log("WARN", msg, kv...) }
func (lg *Logger) Error(msg string, kv ...interface{}) { lg.log("ERROR", msg, kv...) }
