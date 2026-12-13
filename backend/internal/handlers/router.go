package handlers

import (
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
	DB          Pinger
	Tours       TourCreator
	Enrollments EnrollmentCreator
	Contacts    ContactCreator
	Reviews     Reviews
}

// Options are the router settings that come from the configuration.
type Options struct {
	Production     bool
	AllowedOrigins []string // sites allowed to call the API from a browser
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

	// Trust no proxy for now: the client IP is the address that connects.
	// The reverse proxy will be trusted explicitly at deployment (milestone 9),
	// otherwise every visitor would share the rate limit of the proxy's IP.
	_ = router.SetTrustedProxies(nil)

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

	return router
}
