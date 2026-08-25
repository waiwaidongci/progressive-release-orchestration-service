package logging

import (
	"context"
	"encoding/json"
	"log"
	"os"
)

type Logger struct{ l *log.Logger }

func New() *Logger { return &Logger{l: log.New(os.Stdout, "", log.LstdFlags|log.LUTC)} }
func (x *Logger) Info(_ context.Context, msg string, fields map[string]any) {
	x.write("info", msg, fields)
}
func (x *Logger) Error(_ context.Context, msg string, err error, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["error"] = err.Error()
	x.write("error", msg, fields)
}
func (x *Logger) write(level, msg string, fields map[string]any) {
	if fields == nil {
		fields = map[string]any{}
	}
	fields["level"] = level
	fields["message"] = msg
	b, _ := json.Marshal(fields)
	x.l.Print(string(b))
}
