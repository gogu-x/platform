package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) newRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), corsMiddleware())
	s.registerRoutes(router)
	return router
}

func (s *Server) registerRoutes(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "platform"})
	})

	api := r.Group("/api/v1")
	s.registerIdentity(api)
	s.registerDirectoryRoutes(api)
	s.registerHandshakeRoutes(api)

	// Client & GS entry routes: routed automatically via Bearer Project Token OR public X-App-Key.
	entry := api.Group("")
	entry.Use(s.projectEntryMiddleware())
	s.registerAuthRoutes(entry)

	// Admin routes: require a project-specific PF session (public client X-App-Key is rejected).
	admin := api.Group("")
	admin.Use(s.requirePF)
	s.registerAdminRoutes(admin)
	gmt := api.Group("/gmt", s.projectTokenMiddleware("gmt"))
	gmt.POST("/lookup", s.lookupAccount)
	gmt.PUT("/servers", s.syncZone)
}
