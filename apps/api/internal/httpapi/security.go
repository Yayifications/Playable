package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxRequestBodyBytes int64 = 64 * 1024

func securityHeaders(production bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Header("Content-Security-Policy", "default-src 'none'; script-src 'self' https://unpkg.com 'unsafe-inline'; style-src 'self' https://unpkg.com 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		ctx.Header("Referrer-Policy", "no-referrer")
		ctx.Header("X-Content-Type-Options", "nosniff")
		ctx.Header("X-Frame-Options", "DENY")
		ctx.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if production {
			ctx.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		ctx.Next()
	}
}

func limitRequestBody() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		switch ctx.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			if ctx.Request.ContentLength > maxRequestBodyBytes {
				writeError(ctx, http.StatusRequestEntityTooLarge, "request_too_large", "The request body is too large.")
				ctx.Abort()
				return
			}
			ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxRequestBodyBytes)
		}
		ctx.Next()
	}
}

func bindJSON(ctx *gin.Context, destination any) bool {
	if err := ctx.ShouldBindJSON(destination); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeError(ctx, http.StatusRequestEntityTooLarge, "request_too_large", "The request body is too large.")
			return false
		}
		return false
	}
	return true
}

func securityEvent(event string, attributes ...any) {
	slog.Warn("security event", append([]any{"event", event}, attributes...)...)
}
