package internal

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/platform/store"
)

func (s *Server) registerAdminRoutes(r *gin.RouterGroup) {
	admin := r.Group("/admin")
	admin.GET("/snapshot", s.handleGetSnapshot)

	authCfg := admin.Group("/auth")
	authCfg.PUT("", s.handleUpdateAuth)
	authCfg.POST("/rotate-secret", s.handleRotateSecret)

	channels := admin.Group("/channels")
	channels.POST("", s.handleUpsertChannel(true))
	channels.PUT("/:code", s.handleUpsertChannel(false))

	admin.PUT("/login-methods/:index", s.handleUpdateLoginMethod)
	admin.PUT("/rule", s.handleUpdateRule)

	accounts := admin.Group("/accounts")
	accounts.POST("", s.handleAdminCreateAccount)
	accounts.POST("/bulk", s.handleBulkAccounts)
	accounts.POST("/:uid/simulate-login", s.handleSimulateLogin)
}

func (s *Server) handleGetSnapshot(c *gin.Context) {
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &project.GetSnapshotReq{})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s *Server) handleUpdateAuth(c *gin.Context) {
	var req project.UpdateAuthReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s *Server) handleRotateSecret(c *gin.Context) {
	var req project.RotateSecretReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &req)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s *Server) handleUpsertChannel(createOnly bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req store.UpsertChannelRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
			return
		}
		if !createOnly {
			req.Code = c.Param("code")
		}
		if req.Extras == nil {
			req.Extras = []store.ChannelExtra{}
		}
		v, err := s.callProject(projectID(c), c.GetString("projectName"), &project.UpsertChannelReq{
			Channel: store.ChannelConfig{
				Code: req.Code, Name: req.Name, Platform: req.Platform,
				Enabled: req.Enabled, Version: req.Version, MinVersion: req.MinVersion,
				CDNURL: req.CDNURL, UpdateURL: req.UpdateURL, ReviewMode: req.ReviewMode, Extras: req.Extras,
			},
			CreateOnly: createOnly, Reason: req.Reason,
		})
		if err != nil {
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, v)
	}
}

func (s *Server) handleUpdateLoginMethod(c *gin.Context) {
	idx, err := strconv.Atoi(c.Param("index"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	var req store.UpdateLoginMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &project.UpdateLoginMethodReq{Index: idx, On: req.On, Reason: req.Reason})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s *Server) handleUpdateRule(c *gin.Context) {
	var req store.UpdateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &project.UpdateRuleReq{Rule: req.Rule, Reason: req.Reason})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s *Server) handleAdminCreateAccount(c *gin.Context) {
	var req store.AdminCreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &project.CreateAccountReq{
		ChannelCode: req.ChannelCode, Account: req.Account, Nickname: req.Nickname, Password: req.Password,
		ServerID: req.SID, Channel: req.Channel, White: req.White, Reason: req.Reason,
	})
	if resp, ok := v.(*project.CreateAccountResp); ok && resp.Code != store.ErrCodeOK {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": resp.Code})
		return
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (s *Server) handleBulkAccounts(c *gin.Context) {
	var req store.BulkAccountsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &project.BulkAccountsReq{UIDs: req.UIDs, Action: req.Action, Reason: req.Reason})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": v})
}

func (s *Server) handleSimulateLogin(c *gin.Context) {
	uid, err := strconv.ParseUint(c.Param("uid"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), c.GetString("projectName"), &project.SimulateLoginReq{UID: uid})
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"result": v})
}
