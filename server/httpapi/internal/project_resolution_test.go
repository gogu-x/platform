package internal

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gogu-x/platform/def"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/tree"
)

type initRepo struct {
	project.Repository
	init func() error
}

func (r initRepo) Init(id, name string) error {
	if err := r.init(); err != nil {
		return err
	}
	return r.Repository.Init(id, name)
}

func TestResolveProjectConcurrentInitAndCache(t *testing.T) {
	var calls atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	factory := project.MemoryRepoFactory()
	reg := tree.SpawnOne(project.NewRegistryActor(func(id string) project.Repository {
		return initRepo{factory(id), func() error {
			if id == "SLOW" {
				if calls.Add(1) == 1 {
					close(started)
				}
				<-release
			}
			return nil
		}}
	}))
	defer tree.Stop(reg)
	defer func() {
		for _, id := range []string{"SLOW", "FAST"} {
			if pid, ok := tree.Lookup(def.PlatformProjectActorName(id)); ok {
				tree.Stop(pid)
			}
		}
	}()
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	first := tree.Request(reg, &project.ResolveProjectReq{ProjectID: " slow "})
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("initialization did not start")
	}
	second := tree.Request(reg, &project.ResolveProjectReq{ProjectID: "SLOW"})
	fast := tree.Request(reg, &project.ResolveProjectReq{ProjectID: "fast"})
	if _, err := fast.AwaitTimeout(2 * time.Second); err != nil {
		t.Fatal("another project was blocked:", err)
	}
	close(release)
	a, err := first.AwaitTimeout(2 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	b, err := second.AwaitTimeout(2 * time.Second)
	if err != nil || a != b || calls.Load() != 1 {
		t.Fatalf("duplicate initialization: %v %v %v calls=%d", a, b, err, calls.Load())
	}
	s := &Server{}
	tree.Stop(a.(tree.PID))
	restarted, err := s.resolveProject("slow", "")
	if err != nil || restarted == a || calls.Load() != 2 {
		t.Fatalf("stale PID: %v %v", restarted, err)
	}
	tree.Stop(reg)
	if cached, err := s.resolveProject(" Slow ", ""); err != nil || cached != restarted {
		t.Fatalf("cache hit required the registry: %v %v", cached, err)
	}
}

func TestResolveProjectRetryAfterFailure(t *testing.T) {
	var calls atomic.Int32
	failure := errors.New("initialization failed")
	reg := tree.SpawnOne(project.NewRegistryActor(func(id string) project.Repository {
		return initRepo{project.MemoryRepoFactory()(id), func() error {
			if calls.Add(1) == 1 {
				return failure
			}
			return nil
		}}
	}))
	defer tree.Stop(reg)
	s := &Server{}
	if _, err := s.resolveProject("retry", ""); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	pid, err := s.resolveProject("retry", "")
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Stop(pid)
	if calls.Load() != 2 {
		t.Fatal("failed initialization was cached")
	}
}
