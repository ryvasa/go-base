package database

import (
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	gormlogger "gorm.io/gorm/logger"
)

// GormLogger is a custom GORM logger that includes correlation ID
type GormLogger struct {
	logger *logrus.Logger
	level  gormlogger.LogLevel
}

// NewGormLogger creates a new GORM logger with correlation ID support
func NewGormLogger(logger *logrus.Logger, level gormlogger.LogLevel) gormlogger.Interface {
	return &GormLogger{
		logger: logger,
		level:  level,
	}
}

// LogMode sets the log level
func (l *GormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	return &GormLogger{
		logger: l.logger,
		level:  level,
	}
}

// Info logs info level messages
func (l *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Info {
		entry := l.getLoggerWithContext(ctx)
		entry.Infof(msg, data...)
	}
}

// Warn logs warning level messages
func (l *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Warn {
		entry := l.getLoggerWithContext(ctx)
		entry.Warnf(msg, data...)
	}
}

// Error logs error level messages
func (l *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Error {
		entry := l.getLoggerWithContext(ctx)
		entry.Errorf(msg, data...)
	}
}

// Trace logs SQL queries with execution time and other details
func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if l.level <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	entry := l.getLoggerWithContext(ctx)

	switch {
	case err != nil && l.level >= gormlogger.Error:
		sql, rows := fc()
		entry.WithFields(logrus.Fields{
			"error":          err.Error(),
			"duration":       fmt.Sprintf("[%.3fms]", float64(elapsed.Nanoseconds())/1e6),
			"rows_affected":  rows,
			"sql":            sql,
			"database_event": "query_error",
		}).Error("Database query failed")

	case elapsed > 200*time.Millisecond && l.level >= gormlogger.Warn:
		sql, rows := fc()
		entry.WithFields(logrus.Fields{
			"duration":       fmt.Sprintf("[%.3fms]", float64(elapsed.Nanoseconds())/1e6),
			"rows_affected":  rows,
			"sql":            sql,
			"database_event": "slow_query",
			"threshold":      "200ms",
		}).Warn("Slow database query detected")

	case l.level >= gormlogger.Info:
		sql, rows := fc()
		entry.WithFields(logrus.Fields{
			"duration":       fmt.Sprintf("[%.3fms]", float64(elapsed.Nanoseconds())/1e6),
			"rows_affected":  fmt.Sprintf("[rows:%d]", rows),
			"sql":            sql,
			"database_event": "query_executed",
		}).Info("Database query executed")
	}
}

// getLoggerWithContext extracts correlation ID and request ID from context
func (l *GormLogger) getLoggerWithContext(ctx context.Context) *logrus.Entry {
	entry := l.logger.WithFields(logrus.Fields{})

	// Extract correlation ID from context
	if correlationID := ctx.Value("correlation_id"); correlationID != nil {
		entry = entry.WithField("correlation_id", correlationID)
	}

	// Extract request ID from context
	if requestID := ctx.Value("request_id"); requestID != nil {
		entry = entry.WithField("request_id", requestID)
	}

	return entry
}
