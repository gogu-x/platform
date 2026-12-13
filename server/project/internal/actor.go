package internal

import (
	"fmt"
	"reflect"

	"github.com/gogu-x/platform/def"
	"github.com/gogu-x/platform/store"
	"github.com/gogu-x/tree"
	"github.com/gogu-x/tree/tlog"
)

// RepoFactory creates an isolated Repository for a single project.
type RepoFactory func(projectID string) Repository

type messageHandler func(msg interface{}) (interface{}, error)

// Only the registry mailbox owns pending. Live PIDs are indexed by tree.
type RegistryActor struct {
	factory RepoFactory
	pending map[string][]*tree.Envelope
}

type projectInitialized struct {
	id   string
	repo Repository
	err  error
}

func NewRegistryActor(factory RepoFactory) *RegistryActor {
	return &RegistryActor{
		factory: factory,
		pending: make(map[string][]*tree.Envelope),
	}
}

func (r *RegistryActor) Name() string     { return def.PlatformRegistry }
func (r *RegistryActor) MailboxSize() int { return 65536 }
func (r *RegistryActor) OnInit(_ tree.Context) {
	tlog.Info("[platform/RegistryActor] 启动多项目隔离注册中心")
}
func (r *RegistryActor) OnStop(_ tree.Context) {
	for _, waiters := range r.pending {
		for _, env := range waiters {
			env.Respond(nil, tree.ErrActorNotFound)
		}
	}
	clear(r.pending)
}

func (r *RegistryActor) HandleMessage(ctx tree.Context, msg interface{}) {
	if done, ok := msg.(*projectInitialized); ok {
		r.finish(done)
		return
	}
	req, ok := msg.(*ResolveProjectReq)
	if !ok {
		ctx.Response(nil, fmt.Errorf("registry: unexpected message %T", msg))
		return
	}
	id, err := store.NormalizeProjectID(req.ProjectID)
	if err != nil {
		ctx.Response(nil, err)
		return
	}
	// Another request may have completed between the HTTP lookup and delivery.
	if pid, exists := tree.Lookup(def.PlatformProjectActorName(id)); exists {
		ctx.Response(pid, nil)
		return
	}
	env := ctx.RequestEnvelope()
	if env == nil {
		return
	}
	r.pending[id] = append(r.pending[id], env)
	if len(r.pending[id]) == 1 {
		go r.initialize(ctx.Self(), id, req.DefaultName)
	}
}

func (r *RegistryActor) initialize(self tree.PID, id, name string) {
	done := &projectInitialized{id: id}
	defer func() {
		if v := recover(); v != nil {
			done.err = fmt.Errorf("project %s initialization panic: %v", id, v)
		}
		tree.Send(self, done)
	}()
	done.repo = r.factory(id)
	done.err = done.repo.Init(id, name)
}

func (r *RegistryActor) finish(done *projectInitialized) {
	waiters := r.pending[done.id]
	delete(r.pending, done.id)
	var pid tree.PID
	err := done.err
	defer func() {
		// SpawnOne may reject new actors during shutdown.
		if v := recover(); v != nil {
			err = fmt.Errorf("project %s spawn failed: %v", done.id, v)
		}
		if err != nil {
			tlog.Error("[platform/RegistryActor] 初始化项目失败, project=%s err=%v", done.id, err)
		}
		for _, env := range waiters {
			env.Respond(pid, err)
		}
	}()
	if err == nil {
		pid = tree.SpawnOne(NewProjectActor(done.id, done.repo, 64))
	}
}

// ProjectActor isolates all state, storage, credentials, and concurrency for a single project.
type ProjectActor struct {
	projectID string
	repo      Repository
	sem       chan struct{}
	routes    map[reflect.Type]messageHandler
}

func NewProjectActor(projectID string, repo Repository, maxConcurrency int) *ProjectActor {
	if maxConcurrency <= 0 {
		maxConcurrency = 64
	}
	p := &ProjectActor{
		projectID: projectID,
		repo:      repo,
		sem:       make(chan struct{}, maxConcurrency),
		routes:    make(map[reflect.Type]messageHandler),
	}
	p.registerRoutes()
	return p
}

func (p *ProjectActor) Name() string          { return def.PlatformProjectActorName(p.projectID) }
func (p *ProjectActor) MailboxSize() int      { return 131072 }
func (p *ProjectActor) OnInit(_ tree.Context) {}
func (p *ProjectActor) OnStop(_ tree.Context) {}

func (p *ProjectActor) register(msg interface{}, fn messageHandler) {
	p.routes[reflect.TypeOf(msg)] = fn
}

func (p *ProjectActor) HandleMessage(ctx tree.Context, msg interface{}) {
	env := ctx.RequestEnvelope()
	if env == nil {
		return
	}
	p.sem <- struct{}{}
	go func() {
		defer func() { <-p.sem }()
		fn, ok := p.routes[reflect.TypeOf(msg)]
		if !ok {
			env.Respond(nil, fmt.Errorf("project[%s]: unsupported message %T", p.projectID, msg))
			return
		}
		res, err := fn(msg)
		env.Respond(res, err)
	}()
}
