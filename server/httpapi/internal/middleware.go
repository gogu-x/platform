package internal

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogu-x/platform/auth"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/platform/store"
)

const ctxKeyProjectID = "gotree.project_id"

func projectID(c *gin.Context) string {
	v, _ := c.Get(ctxKeyProjectID)
	id, _ := v.(string)
	return id
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Project-Token, X-App-Key, X-Project-ID, X-Timestamp, X-Signature")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func extractBearerToken(c *gin.Context) string {
	if raw := strings.TrimSpace(c.GetHeader("Authorization")); raw != "" {
		if strings.HasPrefix(strings.ToLower(raw), "bearer ") {
			return strings.TrimSpace(raw[7:])
		}
	}
	return strings.TrimSpace(c.GetHeader("X-Project-Token"))
}

func extractAppKey(c *gin.Context) string {
	if key := strings.TrimSpace(c.GetHeader("X-App-Key")); key != "" {
		return key
	}
	return strings.TrimSpace(c.Query("app_key"))
}

// parseProjectIDFromAppKey extracts the project ID prefix from an AppKey formatted as "ak_<projectId>_<hex>".
func parseProjectIDFromAppKey(appKey string) (string, bool) {
	if !strings.HasPrefix(appKey, "ak_") {
		return "", false
	}
	rest := appKey[3:]
	idx := strings.LastIndexByte(rest, '_')
	if idx <= 0 {
		return "", false
	}
	pid, err := store.NormalizeProjectID(rest[:idx])
	if err != nil {
		return "", false
	}
	return pid, true
}

// projectTokenMiddleware requires a signed scope-specific project routing token.
func (s *Server) projectTokenMiddleware(required string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearerToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"ok":   false,
				"code": int32(store.ErrCodeUnauthorized),
			})
			return
		}
		pid, _, scope, err := auth.VerifyProjectToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"ok":   false,
				"code": int32(store.ErrCodeUnauthorized),
			})
			return
		}
		if scope != required {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"ok":   false,
				"code": int32(store.ErrCodeUnauthorized),
			})
			return
		}
		c.Set(ctxKeyProjectID, pid)
		c.Next()
	}
}

// projectEntryMiddleware resolves the target isolated ProjectActor from either:
// 1. A signed Bearer project token (GS / Gate), OR
// 2. A public client entry key (X-App-Key header or app_key query param) verified against the project's AppKey.
func (s *Server) projectEntryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if token := extractBearerToken(c); token != "" {
			pid, _, scope, err := auth.VerifyProjectToken(token)
			if err != nil || scope != "gs" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"ok":   false,
					"code": int32(store.ErrCodeUnauthorized),
				})
				return
			}
			c.Set(ctxKeyProjectID, pid)
			c.Next()
			return
		}

		appKey := extractAppKey(c)
		pid, ok := parseProjectIDFromAppKey(appKey)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"ok":   false,
				"code": int32(store.ErrCodeUnauthorized),
			})
			return
		}
		if !s.projectExistsInDirectory(pid) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"ok":   false,
				"code": int32(store.ErrCodeUnauthorized),
			})
			return
		}
		v, err := s.callProject(pid, "", &project.GetMetaReq{})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"ok":   false,
				"code": int32(store.ErrCodeUnauthorized),
			})
			return
		}
		meta := v.(*store.ProjectMeta)
		if subtle.ConstantTimeCompare([]byte(meta.Auth.AppKey), []byte(appKey)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"ok":   false,
				"code": int32(store.ErrCodeUnauthorized),
			})
			return
		}
		c.Set(ctxKeyProjectID, pid)
		c.Next()
	}
}

func (s *Server) registerHandshakeRoutes(r *gin.RouterGroup) {
	p := r.Group("/project")
	p.POST("/handshake", s.handleProjectHandshake)
}

// handleProjectHandshake authenticates a game server / gate once
// and issues a stateless project routing token for all subsequent HTTP calls.
func (s *Server) handleProjectHandshake(c *gin.Context) {
	var req store.HandshakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	pid, err := store.NormalizeProjectID(req.ProjectID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = "gs"
	}
	if scope != "gs" && scope != "gmt" {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "code": store.ErrCodeParam})
		return
	}

	if strings.TrimSpace(req.AppKey) == "" || strings.TrimSpace(req.AppSecret) == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"ok":   false,
			"code": int32(store.ErrCodeUnauthorized),
		})
		return
	}
	if !s.projectExistsInDirectory(pid) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"ok":   false,
			"code": int32(store.ErrCodeUnauthorized),
		})
		return
	}

	v, err := s.callProject(pid, req.Name, &project.GetMetaReq{})
	if err != nil {
		respondError(c, err)
		return
	}
	meta := v.(*store.ProjectMeta)

	if subtle.ConstantTimeCompare([]byte(meta.Auth.AppKey), []byte(req.AppKey)) != 1 ||
		subtle.ConstantTimeCompare([]byte(meta.Auth.AppSecret), []byte(req.AppSecret)) != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"ok":   false,
			"code": int32(store.ErrCodeUnauthorized),
		})
		return
	}
	const ttl = 2 * time.Hour
	token, err := auth.SignProjectToken(pid, meta.Auth.AppKey, scope, ttl)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"ok": false, "code": store.ErrCodeInternal})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"ok":         true,
		"project_id": pid,
		"token":      token,
		"expires_in": int(ttl.Seconds()),
	})
}

func (s *Server) projectExistsInDirectory(pid string) bool {
	_, ok := s.directoryProject(pid)
	return ok
}

// isGameProject 在管理员请求时再次确认项目未被移除。
func (s *Server) isGameProject(pid string) bool {
	entry, ok := s.directoryProject(pid)
	return ok && entry.Category == "game"
}

// directoryProject 从项目中心读取真实项目，目录不可用时拒绝准入。
func (s *Server) directoryProject(pid string) (store.DirectoryProject, bool) {
	if s.dirRepo != nil {
		dir, err := s.dirRepo.Load()
		if err == nil && dir != nil {
			for _, entry := range dir.Projects {
				if strings.EqualFold(entry.ID, pid) {
					return entry, true
				}
			}
		}
	}
	return store.DirectoryProject{}, false
}

func (s *Server) requirePF(c *gin.Context) {
	pid := strings.ToUpper(strings.TrimSpace(c.GetHeader("X-Project-ID")))
	if _, _, ok := s.identity.resolve(extractBearerToken(c), "pf", pid, false); !ok {
		c.AbortWithStatus(401)
		return
	}
	entry, ok := s.directoryProject(pid)
	if !ok || entry.Category != "game" {
		c.AbortWithStatus(403)
		return
	}
	c.Set(ctxKeyProjectID, pid)
	c.Set("projectName", entry.Name)
	c.Next()
}
