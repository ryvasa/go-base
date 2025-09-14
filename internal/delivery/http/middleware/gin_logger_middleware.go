package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type GinLoggerMiddleware struct {
	logger *logrus.Logger
}

func NewGinLoggerMiddleware(logger *logrus.Logger) *GinLoggerMiddleware {
	return &GinLoggerMiddleware{
		logger: logger,
	}
}

// Handle returns a Gin middleware that logs requests with correlation ID
func (m *GinLoggerMiddleware) Handle() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Get correlation ID from context
		correlationID := ""
		requestID := ""

		if param.Keys != nil {
			if cid, exists := param.Keys[CorrelationIDKey]; exists {
				correlationID = cid.(string)
			}
			if rid, exists := param.Keys[RequestIDKey]; exists {
				requestID = rid.(string)
			}
		}

		// Create log entry with correlation context
		entry := m.logger.WithFields(logrus.Fields{
			"client_ip":      param.ClientIP,
			"method":         param.Method,
			"path":           param.Path,
			"protocol":       param.Request.Proto,
			"status_code":    param.StatusCode,
			"latency":        param.Latency.String(),
			"latency_ms":     float64(param.Latency.Nanoseconds()) / 1e6,
			"user_agent":     param.Request.UserAgent(),
			"response_size":  param.BodySize,
			"referer":        param.Request.Referer(),
			"correlation_id": correlationID,
			"request_id":     requestID,
			"gin_access_log": true,
		})

		// Determine log level based on status code
		switch {
		case param.StatusCode >= 500:
			entry.Error("HTTP request completed with server error")
		case param.StatusCode >= 400:
			entry.Warn("HTTP request completed with client error")
		case param.StatusCode >= 300:
			entry.Info("HTTP request completed with redirect")
		default:
			entry.Info("HTTP request completed successfully")
		}

		// Return empty string since we're logging via logrus, not gin's default format
		return ""
	})
}

// HandleWithCustomFormat returns a Gin middleware with custom log format
func (m *GinLoggerMiddleware) HandleWithCustomFormat() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Get correlation ID from context
		correlationID := "no-correlation"
		requestID := "no-request-id"

		if param.Keys != nil {
			if cid, exists := param.Keys[CorrelationIDKey]; exists {
				correlationID = cid.(string)
			}
			if rid, exists := param.Keys[RequestIDKey]; exists {
				requestID = rid.(string)
			}
		}

		// Format: [GIN] timestamp | status | latency | clientIP | method path | correlation_id | request_id
		return fmt.Sprintf("[GIN] %v | %3d | %13v | %15s | %-7s %#v | correlation_id=%s | request_id=%s\n",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			param.StatusCode,
			param.Latency,
			param.ClientIP,
			param.Method,
			param.Path,
			correlationID,
			requestID,
		)
	})
}

// HandleMinimal returns a minimal Gin logger that just adds correlation info to default format
func (m *GinLoggerMiddleware) HandleMinimal() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Get correlation ID from context
		correlationID := ""
		requestID := ""

		if param.Keys != nil {
			if cid, exists := param.Keys[CorrelationIDKey]; exists {
				correlationID = cid.(string)
			}
			if rid, exists := param.Keys[RequestIDKey]; exists {
				requestID = rid.(string)
			}
		}

		// Use default gin format but add correlation info
		var statusColor, methodColor, resetColor string
		if param.IsOutputColor() {
			statusColor = param.StatusCodeColor()
			methodColor = param.MethodColor()
			resetColor = param.ResetColor()
		}

		// Build the log message with correlation info
		logMessage := fmt.Sprintf("[GIN] %v |%s %3d %s| %13v | %15s |%s %-7s %s %#v",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			statusColor, param.StatusCode, resetColor,
			param.Latency,
			param.ClientIP,
			methodColor, param.Method, resetColor,
			param.Path,
		)

		// Add correlation info if available
		if correlationID != "" || requestID != "" {
			logMessage += fmt.Sprintf(" | correlation_id=%s | request_id=%s", correlationID, requestID)
		}

		return logMessage + "\n"
	})
}
