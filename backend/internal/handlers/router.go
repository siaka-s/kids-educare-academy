package handlers

import (
	"github.com/gin-gonic/gin"
)

// NewRouter builds the Gin router with every API route.
func NewRouter(db Pinger, production bool) *gin.Engine {
	if production {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	// Trust no proxy for now: the client IP is the address that connects.
	// The reverse proxy will be trusted explicitly at deployment (milestone 9).
	_ = router.SetTrustedProxies(nil)

	v1 := router.Group("/api/v1")
	v1.GET("/health", NewHealthHandler(db).Check)

	return router
}
