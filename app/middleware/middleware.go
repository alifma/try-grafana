package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// LoggerMiddleware buat logging semua HTTP requests
func LoggerMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		logEvent := log.Info()
		if param.StatusCode >= 400 {
			if param.StatusCode >= 500 {
				logEvent = log.Error()
			} else {
				logEvent = log.Warn()
			}
		}

		requestID := "unknown"
		if val, exists := param.Keys["request_id"]; exists {
			requestID = val.(string)
		}

		logEvent.
			Str("client_ip", param.ClientIP).
			Str("method", param.Method).
			Str("path", param.Path).
			Int("status_code", param.StatusCode).
			Dur("latency", param.Latency).
			Str("user_agent", param.Request.UserAgent()).
			Int("body_size", param.BodySize).
			Str("request_id", requestID).
			Msg("HTTP Request")

		return ""
	})
}

// RequestIDMiddleware nambahin request ID di tiap request
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := generateRequestID()
		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)

		log.Debug().
			Str("request_id", requestID).
			Str("path", c.Request.URL.Path).
			Msg("Request ID generated")

		c.Next()
	}
}

// RecoveryMiddleware buat handle panic
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		requestID, exists := c.Get("request_id")
		if !exists {
			requestID = "unknown"
		}
		log.Error().
			Interface("panic", recovered).
			Str("request_id", requestID.(string)).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("client_ip", c.ClientIP()).
			Msg("Panic recovered")

		c.JSON(500, gin.H{
			"error":      "Internal server error",
			"request_id": requestID,
		})
	})
}

// CORSMiddleware buat handle CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")

		if c.Request.Method == "OPTIONS" {
			log.Debug().
				Str("method", c.Request.Method).
				Str("path", c.Request.URL.Path).
				Msg("CORS preflight request")
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// generateRequestID buat generate request ID sederhana
func generateRequestID() string {
	return time.Now().Format("20060102150405") + "-" + uuid.NewString()
}
