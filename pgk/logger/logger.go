package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/natefinch/lumberjack"
	"github.com/rs/zerolog"
)

type contextKey string

const TraceIdKey contextKey = "trace_id"

var Log *zerolog.Logger

type LoggerConfig struct {
	Level      string
	Filename   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
	IsDev      string
}

func InitLogger(config LoggerConfig) {
	Log = NewLogger(config)
}

func NewLogger(config LoggerConfig) *zerolog.Logger {
	level, err := zerolog.ParseLevel(config.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}

	fileWriter := &lumberjack.Logger{
		Filename:   config.Filename,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	}

	var writer io.Writer = fileWriter

	if config.IsDev == "development" {
		var consoleWriter io.Writer

		if filepath.Base(config.Filename) == "app.log" {
			consoleWriter = zerolog.ConsoleWriter{
				Out:        os.Stdout,
				TimeFormat: time.RFC3339,
			}
		} else {
			consoleWriter = PrettyJSONWriter{
				Writer: os.Stdout,
			}
		}

		writer = zerolog.MultiLevelWriter(
			consoleWriter,
			fileWriter,
		)
	}

	log := zerolog.New(
		zerolog.SyncWriter(writer),
	).
		Level(level).
		With().
		Timestamp().
		Logger()

	return &log
}

type PrettyJSONWriter struct {
	Writer io.Writer
}

func (w PrettyJSONWriter) Write(p []byte) (int, error) {
	var prettyJSON bytes.Buffer

	if err := json.Indent(
		&prettyJSON,
		p,
		"",
		"  ",
	); err != nil {
		return w.Writer.Write(p)
	}

	n, err := w.Writer.Write(prettyJSON.Bytes())

	if err != nil {
		return 0, err
	}

	if n != prettyJSON.Len() {
		return 0, io.ErrShortWrite
	}

	return len(p), nil
}

func GetTraceID(ctx context.Context) string {
	traceID, _ := ctx.Value(TraceIdKey).(string)
	return traceID
}
