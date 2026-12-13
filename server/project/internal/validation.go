package internal

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gogu-x/platform/auth"
	"github.com/gogu-x/platform/store"
	"time"
)

var (
	ErrNotFound      = errors.New("record not found")
	ErrAlreadyExists = errors.New("record already exists")
	ErrInvalidParam  = errors.New("invalid parameter")
)

// CheckDenied evaluates whether an account is allowed to enter its assigned server.
func CheckDenied(meta *store.ProjectMeta, servers []store.Server, a *store.Account) string {
	if !meta.Enabled {
		return store.ResultProjectDisabled
	}
	var srv *store.Server
	for i := range servers {
		if servers[i].ID == a.ServerId {
			srv = &servers[i]
			break
		}
	}
	if srv != nil && !srv.Open {
		return store.ResultServerMaintenance
	}
	if a.Blocked {
		return store.ResultAccountBlocked
	}
	if a.Channel >= 0 && a.Channel < len(meta.Login) && !meta.Login[a.Channel] {
		return store.ResultMethodDisabled
	}
	rule := meta.Rule
	if srv != nil && srv.Rule != nil {
		rule = *srv.Rule
	}
	if rule == store.RulePaused {
		return store.ResultLoginPaused
	}
	if rule == store.RuleWhitelist && !a.White {
		return store.ResultWhitelistRequired
	}
	return ""
}

// ValidateChannel validates per-channel configuration before persistence.
func ValidateChannel(ch store.ChannelConfig) error {
	if strings.TrimSpace(ch.Code) == "" {
		return fmt.Errorf("%w: channel code is required", ErrInvalidParam)
	}
	if strings.TrimSpace(ch.Name) == "" {
		return fmt.Errorf("%w: channel name is required", ErrInvalidParam)
	}
	if strings.TrimSpace(ch.Version) == "" || strings.TrimSpace(ch.MinVersion) == "" {
		return fmt.Errorf("%w: version and minVersion are required", ErrInvalidParam)
	}
	if strings.TrimSpace(ch.CDNURL) == "" {
		return fmt.Errorf("%w: cdnUrl is required", ErrInvalidParam)
	}
	return nil
}

// SignToken signs a project-isolated JWT token using the project's own AppSecret and TokenTTL.
func SignToken(meta *store.ProjectMeta, uid uint64) (string, error) {
	ttl := time.Duration(meta.Auth.TokenTTL) * time.Second
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return auth.SignProject(uid, meta.ID, meta.Auth.AppSecret, ttl)
}

// VerifyToken verifies a JWT token strictly against this project's isolated AppSecret and ProjectID.
func VerifyToken(meta *store.ProjectMeta, token string) (uint64, error) {
	uid, pid, err := auth.VerifyProject(token, meta.Auth.AppSecret)
	if err != nil {
		return 0, err
	}
	if pid != "" && pid != meta.ID {
		return 0, fmt.Errorf("token project mismatch: got %s want %s", pid, meta.ID)
	}
	return uid, nil
}
