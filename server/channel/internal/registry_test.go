package internal

import (
	"errors"
	"slices"
	"testing"

	"github.com/gogu-x/platform/store"
)

type namedProvider struct {
	DefaultProvider
	name string
}

func (p *namedProvider) Code() string { return p.name }

func TestResolveRegisteredChannelsOnly(t *testing.T) {
	r := NewRegistry()
	r.Register(&namedProvider{name: "  "})
	for _, input := range []string{"", "  ", " DEFAULT "} {
		p, err := r.Resolve(input)
		if err != nil || p.Code() != store.DefaultChannelCode {
			t.Fatalf("unexpected default provider for %q: %v", input, err)
		}
	}
	if p, err := r.Resolve(" VX "); err != nil || p.Code() != "vx" {
		t.Fatalf("canonical channel lookup failed: %v", err)
	}
	if _, err := r.Resolve(" WeChat "); !errors.Is(err, ErrUnsupportedChannel) {
		t.Fatalf("unexpected alias: %v", err)
	}
	custom := &namedProvider{name: " WeChat "}
	before := r.Codes()
	r.Register(custom)
	after := r.Codes()
	if slices.Contains(before, "wechat") || !slices.Contains(after, "wechat") || !slices.IsSorted(after) {
		t.Fatalf("registry codes: %v -> %v", before, after)
	}
	if p, err := r.Resolve("wechat"); err != nil || p != custom {
		t.Fatalf("explicit registration ignored: %v", err)
	}
}
