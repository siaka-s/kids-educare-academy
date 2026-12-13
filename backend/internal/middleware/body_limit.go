// Package middleware contains the Gin middlewares shared by the routes.
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxBodyBytes is the largest request body accepted. Forms are much smaller.
const MaxBodyBytes = 16 << 10 // 16 KiB

// BodyLimit stops reading a request body after MaxBodyBytes.
func BodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)
		c.Next()
	}
}
