package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS lets only the listed sites (origins) call the API from a browser.
//
//   - Allowed origin: CORS headers for that exact origin (never "*").
//   - Other origin, request that changes data (POST, PATCH, DELETE) or
//     preflight: refused with 403 by the API itself.
//   - Other origin, read (GET): no CORS header, so the browser blocks
//     the page from reading the answer.
//   - No Origin header (curl, monitoring): not a browser request from
//     another site, so it goes through.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next()
			return
		}
		// The answer depends on the Origin header: caches must know it.
		c.Header("Vary", "Origin")

		method := c.Request.Method
		preflight := method == http.MethodOptions && c.GetHeader("Access-Control-Request-Method") != ""

		if !allowed[origin] {
			if preflight || changesData(method) {
				slog.Warn("request from a foreign origin refused", "method", method, "path", c.Request.URL.Path)
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "This site is not allowed to call the API."})
				return
			}
			c.Next()
			return
		}

		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true") // admin session cookie
		if preflight {
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
			c.Header("Access-Control-Allow-Headers", "Content-Type")
			c.Header("Access-Control-Max-Age", "600") // browser may reuse the answer 10 minutes
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func changesData(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}
