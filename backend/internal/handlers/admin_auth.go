package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/middleware"
	"github.com/siaka-s/kids-educare-academy/backend/internal/models"
	"github.com/siaka-s/kids-educare-academy/backend/internal/services"
)

// Login attempts per client IP: LoginBurst at once, then one more every
// LoginRefill. Stricter than the forms: it slows down password guessing.
const (
	LoginBurst  = 5
	LoginRefill = time.Minute
)

// Session cookie names. In production the "__Host-" prefix makes the
// browser refuse the cookie unless it is Secure, set by this exact host
// and valid for the whole site: no subdomain can read or overwrite it.
const (
	sessionCookieProd = "__Host-kea_session"
	sessionCookieDev  = "kea_session" // http://localhost: no Secure, so no __Host-
)

// Auth signs admins in and out. services.AuthService implements it.
type Auth interface {
	Login(ctx context.Context, username, password string) (*services.LoginResult, error)
	Logout(ctx context.Context, token string) error
	Authenticate(ctx context.Context, token string) (*models.AdminUser, error)
}

// AuthHandler serves the admin sign-in routes and protects the others.
type AuthHandler struct {
	auth       Auth
	cookieName string
	secure     bool
}

// NewAuthHandler returns an AuthHandler; production turns on Secure cookies.
func NewAuthHandler(auth Auth, production bool) *AuthHandler {
	h := &AuthHandler{auth: auth, cookieName: sessionCookieDev}
	if production {
		h.cookieName, h.secure = sessionCookieProd, true
	}
	return h
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login checks the credentials and sets the session cookie.
func (h *AuthHandler) Login(c *gin.Context) {
	var in loginRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The request could not be read."})
		return
	}

	result, err := h.auth.Login(c.Request.Context(), in.Username, in.Password)
	if errors.Is(err, services.ErrInvalidCredentials) {
		// Neither the username nor the password is logged.
		slog.Warn("admin login failed")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Wrong username or password."})
		return
	}
	if err != nil {
		writeServiceError(c, "admin login", err)
		return
	}

	h.setCookie(c, result.Token, int(time.Until(result.ExpiresAt).Seconds()))
	slog.Info("admin signed in", "admin_id", result.Admin.ID)
	c.JSON(http.StatusOK, gin.H{"username": result.Admin.Username})
}

// Logout deletes the session and the cookie.
func (h *AuthHandler) Logout(c *gin.Context) {
	token, _ := c.Cookie(h.cookieName)
	err := h.auth.Logout(c.Request.Context(), token)

	// Remove the cookie in every case: the browser forgets the session.
	h.setCookie(c, "", -1)
	if err != nil {
		writeServiceError(c, "admin logout", err)
		return
	}
	c.Status(http.StatusNoContent)
}

// RequireAdmin protects the routes after it: only a signed-in admin
// gets through.
func (h *AuthHandler) RequireAdmin() gin.HandlerFunc {
	return middleware.RequireAdmin(h.auth, h.cookieName)
}

// Me returns the signed-in admin, so the site knows who is connected.
func (h *AuthHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"username": middleware.CurrentAdmin(c).Username})
}

// setCookie writes the session cookie; maxAge < 0 deletes it.
func (h *AuthHandler) setCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     h.cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,                    // invisible to JavaScript, so to XSS
		Secure:   h.secure,                // https only, in production
		SameSite: http.SameSiteStrictMode, // never sent by another site
	})
}
