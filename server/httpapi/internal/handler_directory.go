package internal

import (
	"github.com/gogu-x/platform/store"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) registerDirectoryRoutes(r *gin.RouterGroup) {
	dir := r.Group("/directory")
	dir.GET("", s.getDirectory)
	dir.PUT("", s.saveDirectory)
}

func (s *Server) getDirectory(c *gin.Context) {
	data, err := s.dirRepo.Load()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false, "code": store.ErrCodeInternal})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (s *Server) saveDirectory(c *gin.Context) {
	var payload DirectoryPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	if err := s.dirRepo.Save(&payload); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"ok": false, "code": store.ErrCodeInternal})
		return
	}
	c.JSON(http.StatusOK, normalizeDirectory(&payload))
}
