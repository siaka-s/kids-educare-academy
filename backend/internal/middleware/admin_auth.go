package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
)

// adminKey is where RequireAdmin stores the signed-in admin in the Gin context.
const adminKey = "admin"

// SessionAuthenticator finds the admin of a session token.
// services.AuthService implements it.
type SessionAuthenticator interface {
	Authenticate(ctx context.Context, token string) (*models.AdminUser, error)
}

// RequireAdmin lets a request through only with a valid admin session,
// read from the cookie cookieName. Otherwise it answers 401, and the
// route handler never runs.
func RequireAdmin(auth SessionAuthenticator, cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, _ := c.Cookie(cookieName) // no cookie: empty token, refused below

		admin, err := auth.Authenticate(c.Request.Context(), token)
		if errors.Is(err, models.ErrNotSignedIn) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Please sign in."})
			return
		}
		if err != nil {
			slog.Error("check admin session", "error", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "Something went wrong. Please try again.",
			})
			return
		}

		c.Set(adminKey, admin)
		c.Next()
	}
}

// CurrentAdmin returns the admin signed in for this request. It is only
// valid in routes behind RequireAdmin, where it is never nil.
func CurrentAdmin(c *gin.Context) *models.AdminUser {
	admin, _ := c.Get(adminKey)
	a, _ := admin.(*models.AdminUser)
	return a
}
