package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gogu-x/platform/store"
)

func (s *Server) registerDirectoryRoutes(r *gin.RouterGroup) {
	dir := r.Group("/directory")
	dir.GET("", s.centerAuth(false), s.getDirectory)
	dir.PUT("", s.centerAuth(true), s.saveDirectory)
}

func (s *Server) getDirectory(c *gin.Context) {
	data, err := s.dirRepo.Load()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false, "code": store.ErrCodeInternal})
		return
	}
	u := c.MustGet("administrator").(administrator)
	view := *data
	view.Projects = []store.DirectoryProject{}
	for _, p := range data.Projects {
		if visible, ok := visibleProject(p, u); ok {
			view.Projects = append(view.Projects, visible)
		}
	}
	c.JSON(http.StatusOK, view)
}

// OPS 授权独立于游戏项目。只有 OPS 权限时，游戏卡片只保留 OPS 入口。
func visibleProject(p store.DirectoryProject, u administrator) (store.DirectoryProject, bool) {
	if u.Admin {
		return p, true
	}
	showProject := p.Category != "game" || u.allowed("pf", p.ID) || u.allowed("gmt", p.ID)
	showOps := u.allowed("ops", "")
	if !showProject {
		p.AccountURL, p.GMTURL = "", ""
	}
	links := make([]store.DirectoryLink, 0, len(p.Links))
	for _, link := range p.Links {
		if (link.Kind == "ops" && showOps) || (link.Kind != "ops" && showProject) {
			links = append(links, link)
		}
	}
	p.Links = links
	return p, len(links) > 0 || (p.Category == "game" && showProject)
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
