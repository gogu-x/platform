package internal

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogu-x/platform/def"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/platform/store"
	"github.com/gogu-x/tree"
	"github.com/gogu-x/tree/tlog"
)

// Server owns the pure-HTTP Gin platform server lifecycle. Request handling is split by
// resource into handler_*.go files so this type remains an infrastructure boundary.
type Server struct {
	identity *identity
	addr     string
	dirRepo  DirectoryRepository
	httpSrv  *http.Server
	router   *gin.Engine
}

func NewServer(addr string, dirRepo DirectoryRepository) *Server {
	s := &Server{identity: newIdentity(), addr: addr, dirRepo: dirRepo}
	s.router = s.newRouter()
	return s
}

func (s *Server) Handler() http.Handler { return s.router }

func (s *Server) Name() string { return def.PF }

func (s *Server) OnInit(_ tree.Context) {
	s.httpSrv = &http.Server{
		Addr:              s.addr,
		Handler:           s.router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		tlog.Info("[platform/httpapi] 启动 Gin HTTP 平台服务, addr=%s", s.addr)
		if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			tlog.Error("[platform/httpapi] HTTP 服务退出, err=%v", err)
		}
	}()
}

func (s *Server) HandleMessage(_ tree.Context, _ interface{}) {}

func (s *Server) OnStop(_ tree.Context) {
	if s.httpSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(ctx)
	}
}

func respondError(c *gin.Context, err error) {
	status, code := http.StatusInternalServerError, store.ErrCodeInternal
	switch {
	case errors.Is(err, project.ErrNotFound):
		status, code = http.StatusNotFound, store.ErrCodeNotFound
	case errors.Is(err, project.ErrAlreadyExists):
		status, code = http.StatusConflict, store.ErrCodeConflict
	case errors.Is(err, project.ErrInvalidParam):
		status, code = http.StatusBadRequest, store.ErrCodeParam
	}
	c.JSON(status, gin.H{"ok": false, "code": code})
}

func (s *Server) resolveProject(pid, defaultName string) (tree.PID, error) {
	id, err := store.NormalizeProjectID(pid)
	if err != nil {
		return tree.PID{}, project.ErrInvalidParam
	}
	// SpawnOne publishes the PID in tree's name index; exit removes it.
	if actorPID, ok := tree.Lookup(def.PlatformProjectActorName(id)); ok {
		return actorPID, nil
	}
	regPID, ok := tree.Lookup(def.PlatformRegistry)
	if !ok {
		return tree.PID{}, errors.New("platform registry unavailable")
	}
	res, err := tree.Request(regPID, &project.ResolveProjectReq{
		ProjectID: id, DefaultName: defaultName,
	}).AwaitTimeout(5 * time.Second)
	if err != nil {
		return tree.PID{}, err
	}
	actorPID, ok := res.(tree.PID)
	if !ok {
		return tree.PID{}, errors.New("invalid project actor pid")
	}
	return actorPID, nil
}

func (s *Server) callProject(pid, defaultName string, msg interface{}) (interface{}, error) {
	actorPID, err := s.resolveProject(pid, defaultName)
	if err != nil {
		return nil, err
	}
	return tree.Request(actorPID, msg).AwaitTimeout(5 * time.Second)
}
