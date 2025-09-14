package middleware

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const (
	CorrelationIDKey    = "correlation_id"
	RequestIDKey        = "request_id"
	CorrelationIDHeader = "X-Correlation-ID"
	RequestIDHeader     = "X-Request-ID"
)

type CorrelationMiddleware struct {
	logger *logrus.Logger
}

func NewCorrelationMiddleware(logger *logrus.Logger) *CorrelationMiddleware {
	return &CorrelationMiddleware{
		logger: logger,
	}
}

// Handle returns a Gin middleware that extracts or generates correlation ID
func (m *CorrelationMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract correlation ID from headers (set by API Gateway)
		correlationID := c.GetHeader(CorrelationIDHeader)
		requestID := c.GetHeader(RequestIDHeader)

		// Generate correlation ID if not present
		if correlationID == "" {
			correlationID = generateCorrelationID()
			m.logger.WithField("generated_correlation_id", correlationID).
				Debug("Generated new correlation ID")
		}

		// Generate request ID if not present
		if requestID == "" {
			requestID = generateRequestID()
		}

		// Store in Gin context
		c.Set(CorrelationIDKey, correlationID)
		c.Set(RequestIDKey, requestID)

		// Store in Go context for downstream services
		ctx := context.WithValue(c.Request.Context(), CorrelationIDKey, correlationID)
		ctx = context.WithValue(ctx, RequestIDKey, requestID)
		c.Request = c.Request.WithContext(ctx)

		// Add correlation ID to response headers for client tracking
		c.Header(CorrelationIDHeader, correlationID)
		c.Header(RequestIDHeader, requestID)

		// Add correlation ID to logger context
		logger := m.logger.WithFields(logrus.Fields{
			CorrelationIDKey: correlationID,
			RequestIDKey:     requestID,
			"method":         c.Request.Method,
			"path":           c.Request.URL.Path,
			"client_ip":      c.ClientIP(),
			"user_agent":     c.GetHeader("User-Agent"),
		})

		// Store enhanced logger in context
		c.Set("logger", logger)

		// Log request start
		logger.WithFields(logrus.Fields{
			"event": "request_start",
			"query": c.Request.URL.RawQuery,
		}).Info("Request started")

		// Record start time
		startTime := time.Now()
		c.Set("start_time", startTime)

		// Process request
		c.Next()

		// Log request completion
		duration := time.Since(startTime)
		logger.WithFields(logrus.Fields{
			"event":            "request_end",
			"status_code":      c.Writer.Status(),
			"response_time":    duration.String(),
			"response_time_ms": float64(duration.Nanoseconds()) / 1e6,
			"response_size":    c.Writer.Size(),
		}).Info("Request completed")
	}
}

// GetCorrelationID extracts correlation ID from Gin context
func GetCorrelationID(c *gin.Context) string {
	if id, exists := c.Get(CorrelationIDKey); exists {
		return id.(string)
	}
	return ""
}

// GetRequestID extracts request ID from Gin context
func GetRequestID(c *gin.Context) string {
	if id, exists := c.Get(RequestIDKey); exists {
		return id.(string)
	}
	return ""
}

// GetLogger extracts enhanced logger from Gin context
func GetLogger(c *gin.Context) *logrus.Entry {
	if logger, exists := c.Get("logger"); exists {
		return logger.(*logrus.Entry)
	}
	// Fallback to basic logger with correlation ID
	return logrus.WithField(CorrelationIDKey, GetCorrelationID(c))
}

// GetCorrelationIDFromContext extracts correlation ID from Go context
func GetCorrelationIDFromContext(ctx context.Context) string {
	if id := ctx.Value(CorrelationIDKey); id != nil {
		return id.(string)
	}
	return ""
}

// GetRequestIDFromContext extracts request ID from Go context
func GetRequestIDFromContext(ctx context.Context) string {
	if id := ctx.Value(RequestIDKey); id != nil {
		return id.(string)
	}
	return ""
}

// generateCorrelationID creates a unique correlation ID
func generateCorrelationID() string {
	timestamp := time.Now().Format("20060102-150405")
	randomBytes := make([]byte, 4)
	rand.Read(randomBytes)
	return fmt.Sprintf("corr-%s-%x", timestamp, randomBytes)
}

// generateRequestID creates a unique request ID
func generateRequestID() string {
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	return fmt.Sprintf("req-%x", randomBytes)
}

// AddCorrelationIDToContext adds correlation ID to context for database operations
func AddCorrelationIDToContext(ctx context.Context, correlationID string) context.Context {
	return context.WithValue(ctx, CorrelationIDKey, correlationID)
}

// LogWithCorrelation creates a logger entry with correlation context
func LogWithCorrelation(ctx context.Context, logger *logrus.Logger) *logrus.Entry {
	correlationID := GetCorrelationIDFromContext(ctx)
	requestID := GetRequestIDFromContext(ctx)

	return logger.WithFields(logrus.Fields{
		CorrelationIDKey: correlationID,
		RequestIDKey:     requestID,
	})
}
