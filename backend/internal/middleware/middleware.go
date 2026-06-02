package middleware

import (
	"net/http"

	"github.com/barkah/qumra/backend/internal/auth"
	"github.com/barkah/qumra/backend/internal/response"
	"github.com/gin-gonic/gin"
)

func CORS(frontendOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == frontendOrigin {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'self'; object-src 'none'")
		c.Next()
	}
}

func DenyAdminUntilAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		response.Fail(c, http.StatusUnauthorized, "unauthorized", "Akses admin membutuhkan autentikasi.")
		c.Abort()
	}
}

func RequireAdminAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := auth.ParseBearer(c.GetHeader("Authorization"), secret)
		if err != nil || claims.Role != "admin" {
			response.Fail(c, http.StatusUnauthorized, "unauthorized", "Akses admin membutuhkan autentikasi.")
			c.Abort()
			return
		}

		c.Set(auth.UserContextKey(), claims)
		c.Next()
	}
}
