package core_logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Vidzher/todo-service/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
	file *os.File
}

type contextKey string

const LoggerKey contextKey = "log"

func FromContext(ctx context.Context) *Logger {
	log, ok := ctx.Value(LoggerKey).(*Logger)
	if !ok {
		panic("no logger in context")
	}

	return log
}

func NewLogger(cfg config.Config) (*Logger, error) {
	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(cfg.Logger.Level)); err != nil {
		return nil, fmt.Errorf("unmarshal log level: %w", err)
	}

	if err := os.MkdirAll(cfg.Logger.Directory, 0755); err != nil {
		return nil, fmt.Errorf("mkdir log directory: %w", err)
	}

	timestamp := time.Now().UTC().Format(time.RFC3339Nano)
	logFilePath := filepath.Join(cfg.Logger.Directory, fmt.Sprintf("%s.log", timestamp))

	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}

	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339Nano)

	zapEncoder := zapcore.NewConsoleEncoder(zapConfig)

	core := zapcore.NewTee(
		zapcore.NewCore(zapEncoder, zapcore.AddSync(os.Stdout), zapLvl),
		zapcore.NewCore(zapEncoder, zapcore.AddSync(logFile), zapLvl),
	)

	zapLogger := zap.New(core, zap.AddCaller())

	return &Logger{Logger: zapLogger, file: logFile}, nil
}

func (l *Logger) Close() {
	if err := l.file.Close(); err != nil {
		fmt.Printf("failed to close app logger: %s", err.Error())
	}
}

func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{Logger: l.Logger.With(fields...), file: l.file}
}

func (l *Logger) Printf(s string, args ...interface{}) {
	str := fmt.Sprintf("%v\n", s)
	fmt.Printf(str, args...)
}
