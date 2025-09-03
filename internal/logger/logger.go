// Package logger contains logging setup and global variable for logger
package logger

import (
	"context"
	"log"

	"github.com/clearthree/gophkeeper/internal/server/config"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"go.uber.org/zap"
)

// Log is a global variable holding the application logger
// It provides a sugared logger interface for convenient logging
var Log *zap.SugaredLogger

// Initialize sets up the logger with the specified log level
// It configures the logging system based on the provided level
// Returns an error if the log level is invalid or configuration fails
func Initialize(level string) error {
	lvl, err := zap.ParseAtomicLevel(level)
	if err != nil {
		return err
	}
	cfg := zap.NewProductionConfig()
	cfg.Level = lvl
	logger, err := cfg.Build()
	if err != nil {
		return err
	}
	Log = logger.Sugar()
	return nil
}

func init() {
	err := Initialize(config.Settings.LogLevel)
	if err != nil {
		log.Fatal("error initializing logger")
	}
}

// InterceptorLogger creates a logging interceptor for gRPC services
// It wraps the provided logger into a format compatible with gRPC middleware
// Returns a logging.Logger instance for use in gRPC interceptors
func InterceptorLogger(l *zap.SugaredLogger) logging.Logger {
	return logging.LoggerFunc(func(_ context.Context, lvl logging.Level, msg string, fields ...any) {
		l.Infoln(fields...)
	})
}
