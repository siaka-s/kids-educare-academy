package middleware

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders adds protective headers to every API response.
//
// The API deliberately sends no CORS header: the site and the API share
// one domain, so the browser blocks every other site from reading responses.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff") // never guess another content type
		h.Set("X-Frame-Options", "DENY")           // never shown inside a frame
		h.Set("Referrer-Policy", "no-referrer")    // never leak the page address
		h.Set("Cache-Control", "no-store")         // responses may hold personal data
		c.Next()
	}
}

// RequireJSON refuses POST and PATCH requests whose body is not JSON (415).
//
// This blocks cross-site request forgery: a hostile page can only send a
// JSON body after a CORS preflight, which this API never approves.
func RequireJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost && c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			c.AbortWithStatusJSON(http.StatusUnsupportedMediaType, gin.H{
				"error": "Requests must be sent as JSON.",
			})
			return
		}
		c.Next()
	}
}
