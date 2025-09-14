package logrus

import (
	"context"
	"os"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

func init() {
	Log = logrus.New()
	Log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z",
	})
	Log.SetOutput(os.Stdout)
	Log.SetLevel(logrus.InfoLevel)
}

// WithContext creates a logger entry with correlation ID and request ID from context
func WithContext(ctx context.Context) *logrus.Entry {
	logger := Log.WithFields(logrus.Fields{})

	if correlationID := ctx.Value("correlation_id"); correlationID != nil {
		logger = logger.WithField("correlation_id", correlationID)
	}

	if requestID := ctx.Value("request_id"); requestID != nil {
		logger = logger.WithField("request_id", requestID)
	}

	return logger
}
