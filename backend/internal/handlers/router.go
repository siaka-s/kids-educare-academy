package handlers

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/siaka-s/kids-educare-academy/backend/internal/middleware"
)

// Public form limits per client IP: FormBurst submissions at once,
// then one more every FormRefill.
const (
	FormBurst  = 5
	FormRefill = 2 * time.Minute
)

// Dependencies are the services the routes need.
type Dependencies struct {
	DB              Pinger
	Tours           TourCreator
	Enrollments     EnrollmentCreator
	Contacts        ContactCreator
	Reviews         Reviews
	Auth            Auth
	TourAdmin       TourAdmin
	EnrollmentAdmin EnrollmentAdmin
	ContactAdmin    ContactAdmin
	ReviewAdmin     ReviewAdmin
}

// Options are the router settings that come from the configuration.
type Options struct {
	Production     bool
	AllowedOrigins []string // sites allowed to call the API from a browser
	TrustedProxies []string // reverse proxies allowed to report the visitor's IP
}

// NewRouter builds the Gin router with every API route.
func NewRouter(deps Dependencies, opts Options) *gin.Engine {
	if opts.Production {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(
		gin.Recovery(),
		middleware.SecurityHeaders(), // first, so even error responses carry them
		middleware.CORS(opts.AllowedOrigins),
		middleware.BodyLimit(),
		middleware.RequireJSON(),
	)

	// Behind the reverse proxy (Caddy), the connecting address is the proxy's:
	// without trusting it, every visitor would share one rate-limit counter.
	// Only the listed proxies may set X-Forwarded-For; nil trusts none.
	// The list is validated by the config, so an error here is a bug.
	if err := router.SetTrustedProxies(opts.TrustedProxies); err != nil {
		panic(fmt.Sprintf("trusted proxies: %v", err))
	}

	v1 := router.Group("/api/v1")
	v1.GET("/health", NewHealthHandler(deps.DB).Check)

	reviews := NewReviewHandler(deps.Reviews)
	v1.GET("/reviews", reviews.List)

	// Public forms: limited per IP against spam. One counter covers all
	// four forms, so a bot cannot spread its requests across them.
	forms := v1.Group("", middleware.NewIPRateLimiter(FormRefill, FormBurst).Middleware())
	forms.POST("/tours", NewTourHandler(deps.Tours).Create)
	forms.POST("/enrollments", NewEnrollmentHandler(deps.Enrollments).Create)
	forms.POST("/contact", NewContactHandler(deps.Contacts).Create)
	forms.POST("/reviews", reviews.Create)

	// Admin sign-in, with its own stricter limit per IP.
	auth := NewAuthHandler(deps.Auth, opts.Production)
	admin := v1.Group("/admin")
	admin.POST("/login", middleware.NewIPRateLimiter(LoginRefill, LoginBurst).Middleware(), auth.Login)
	admin.POST("/logout", auth.Logout)

	// Everything below requires a signed-in admin.
	protected := admin.Group("", auth.RequireAdmin())
	protected.GET("/me", auth.Me)

	tours := NewAdminTourHandler(deps.TourAdmin)
	protected.GET("/tours", tours.List)
	protected.GET("/tours/export", tours.Export)
	protected.PATCH("/tours/:id", tours.Decide)
	protected.DELETE("/tours/:id", tours.Delete)

	enrollments := NewAdminEnrollmentHandler(deps.EnrollmentAdmin)
	protected.GET("/enrollments", enrollments.List)
	protected.PATCH("/enrollments/:id", enrollments.SetStatus)
	protected.DELETE("/enrollments/:id", enrollments.Delete)

	contacts := NewAdminContactHandler(deps.ContactAdmin)
	protected.GET("/contacts", contacts.List)
	protected.PATCH("/contacts/:id", contacts.SetStatus)
	protected.DELETE("/contacts/:id", contacts.Delete)

	reviewAdmin := NewAdminReviewHandler(deps.ReviewAdmin)
	protected.GET("/reviews", reviewAdmin.List)
	protected.PATCH("/reviews/:id", reviewAdmin.SetStatus)

	return router
}
