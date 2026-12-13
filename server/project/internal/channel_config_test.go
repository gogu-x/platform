package internal

import (
	"errors"
	"slices"
	"testing"

	"github.com/gogu-x/platform/channel"
	"github.com/gogu-x/platform/store"
)

func TestChannelConfigUsesRegisteredProviders(t *testing.T) {
	repo := NewMemoryRepository()
	if err := repo.Init("test", "test"); err != nil {
		t.Fatal(err)
	}
	p := &ProjectActor{projectID: "test", repo: repo}
	v, err := p.onGetSnapshot(nil)
	if err != nil {
		t.Fatal(err)
	}
	codes := v.(*store.ProjectSnapshot).ProviderCodes
	if !slices.Equal(codes, channel.DefaultRegistry().Codes()) || !slices.Contains(codes, "vx") {
		t.Fatalf("unexpected providers: %v", codes)
	}
	save := func(code string, create bool) error {
		_, err := p.onUpsertChannel(&UpsertChannelReq{
			CreateOnly: create,
			Channel:    store.ChannelConfig{Code: code, Name: "test", Version: "1", MinVersion: "1", CDNURL: "https://example.com"},
		})
		return err
	}
	if err := save("unknown", true); !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("unregistered create: %v", err)
	}
	if err := save("unknown", false); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update created missing record: %v", err)
	}
	if len(repo.channels) != 0 || len(repo.logs) != 0 {
		t.Fatal("rejected operation changed state")
	}
	repo.channels["legacy"] = store.ChannelConfig{Code: "legacy"}
	if err := save("legacy", false); err != nil {
		t.Fatalf("legacy update: %v", err)
	}
	if err := save(" VX ", true); err != nil {
		t.Fatal(err)
	}
	if err := save("vx", true); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("duplicate create: %v", err)
	}
}
