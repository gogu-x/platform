package internal

import (
	"github.com/gin-gonic/gin"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/platform/store"
)

// lookupAccount 只接受服务间精确查询。
func (s *Server) lookupAccount(c *gin.Context) {
	var req project.LookupReq
	if c.ShouldBindJSON(&req) != nil {
		respondError(c, project.ErrInvalidParam)
		return
	}
	v, err := s.callProject(projectID(c), "", &req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, gin.H{"accounts": v})
}

// syncZone 按项目令牌更新登录准入副本。
func (s *Server) syncZone(c *gin.Context) {
	var zone store.Server
	if c.ShouldBindJSON(&zone) != nil {
		respondError(c, project.ErrInvalidParam)
		return
	}
	if _, err := s.callProject(projectID(c), "", &project.SyncZoneReq{Zone: zone}); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(200, gin.H{"ok": true})
}
