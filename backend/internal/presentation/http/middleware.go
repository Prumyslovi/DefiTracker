package http

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
 "strings"
	"log"

	"github.com/gin-gonic/gin"
)

const requestIDKey = "request_id"

func redactSensitivePath(path string) string {
 parts:=strings.Split(path,"/")
 for i:=1;i<len(parts);i++ { if parts[i-1]=="form" && parts[i]!="" { parts[i]="[token]" } }
 return strings.Join(parts,"/")
}

// RequestIDMiddleware назначает запросу внутренний идентификатор.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var raw [16]byte
		if _, err := rand.Read(raw[:]); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "request initialization failed"})
			return
		}

		requestID := hex.EncodeToString(raw[:])
		c.Set(requestIDKey, requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// SecurityHeadersMiddleware задаёт базовые защитные HTTP-заголовки.
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Writer.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		header.Set("Cross-Origin-Resource-Policy", "same-origin")
		if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
			header.Set("Cache-Control", "no-store")
			header.Set("Pragma", "no-cache")
		}
		c.Next()
	}
}

// MaxRequestBodySize ограничивает размер тела входящего запроса.
func MaxRequestBodySize(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}

// RequireRoles ограничивает маршрут указанными ролями.
func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		if role != "" {
			allowed[role] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		role := c.GetString("user_role")
		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		if _, ok := allowed[role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}


// ErrorLoggingMiddleware записывает серверные ошибки вместе с идентификатором запроса.
func ErrorLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Writer.Status() >= http.StatusInternalServerError {
			log.Printf("Ошибка обработки запроса: id=%s метод=%s путь=%s статус=%d",
				c.GetString(requestIDKey), c.Request.Method, redactSensitivePath(c.Request.URL.Path), c.Writer.Status())
		}
	}
}

// RequestIDForLog форматирует идентификатор запроса для стандартного журнала Gin.
func RequestIDForLog(param gin.LogFormatterParams) string {
	if param.Keys == nil {
		return "неизвестен"
	}
	if value, ok := param.Keys[requestIDKey].(string); ok && value != "" {
		return value
	}
	return "неизвестен"
}
