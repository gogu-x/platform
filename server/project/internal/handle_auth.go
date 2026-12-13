package internal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogu-x/platform/channel"
	"github.com/gogu-x/platform/store"
	"github.com/gogu-x/tree/tlog"
	"golang.org/x/crypto/bcrypt"
)

func (p *ProjectActor) registerAuthRoutes() {
	p.register(&LookupReq{}, p.onLookup)
	p.register(&SyncZoneReq{}, p.onSyncZone)
	p.register(&CreateAccountReq{}, p.onCreateAccount)
	p.register(&LoginReq{}, p.onLogin)
	p.register(&VerifyTokenReq{}, p.onVerifyToken)
	p.register(&GetServerAccountsReq{}, p.onGetServerAccounts)
	p.register(&BulkAccountsReq{}, p.onBulkAccounts)
	p.register(&SimulateLoginReq{}, p.onSimulateLogin)
}

// Resolve the same provider for registration, login and server discovery.
func (p *ProjectActor) authProvider(raw string, info *store.ClientInfo) (channel.Provider, *store.ChannelConfig, error) {
	registry := channel.DefaultRegistry()
	if info != nil && info.Channel != "" {
		if raw != "" && store.NormalizeChannelCode(raw) != store.NormalizeChannelCode(info.Channel) {
			return nil, nil, channel.ErrInvalidCredential
		}
		raw = info.Channel
	}
	provider, err := registry.Resolve(raw)
	if err != nil {
		tlog.Warn("[platform/auth] project=%s resolve channel=%q failed: %v", p.projectID, raw, err)
		return nil, nil, err
	}
	cfg, err := p.repo.GetChannel(provider.Code())
	if err != nil && !errors.Is(err, ErrNotFound) {
		tlog.Warn("[platform/auth] project=%s load channel=%s failed: %v", p.projectID, provider.Code(), err)
		return nil, nil, err
	}
	if cfg != nil && !cfg.Enabled {
		tlog.Warn("[platform/auth] project=%s channel=%s disabled", p.projectID, provider.Code())
		return nil, nil, channel.ErrInvalidCredential
	}
	if err := provider.CheckAuth(cfg, func() (*store.ProjectMeta, error) {
		return p.repo.GetMeta(p.projectID)
	}); err != nil {
		return nil, nil, err
	}
	return provider, cfg, nil
}

// serverAccess 仅使用 GMT 发布的区服目录，查询失败时禁止绕过维护。
func (p *ProjectActor) serverAccess(id uint32) ([]store.Server, store.ErrCode) {
	servers, err := p.repo.ListServers()
	if err != nil {
		return nil, store.ErrCodeInternal
	}
	for _, srv := range servers {
		if srv.ID == id {
			if !srv.Open {
				return nil, store.ErrCodeUnauthorized
			}
			return servers, store.ErrCodeOK
		}
	}
	return nil, store.ErrCodeServerNotFound
}

func (p *ProjectActor) onCreateAccount(msg interface{}) (interface{}, error) {
	req := msg.(*CreateAccountReq)
	if _, code := p.serverAccess(req.ServerID); code != store.ErrCodeOK {
		return &CreateAccountResp{Code: code}, nil
	}
	provider, cfg, err := p.authProvider(req.ChannelCode, req.ClientInfo)
	if err != nil {
		return &CreateAccountResp{Code: store.ErrCodeUnauthorized}, nil
	}
	chCode := provider.Code()
	if !provider.UsesLocalAccount() {
		ident, err := provider.AuthLogin(context.Background(), cfg, channel.LoginPayload{Code: req.Code, ServerID: req.ServerID})
		if err != nil {
			return &CreateAccountResp{Code: store.ErrCodeUnauthorized}, nil
		}
		req.Account, req.OpenID, req.Nickname, req.Password, req.Channel = ident.Account, ident.OpenID, ident.Nickname, "", ident.ChannelMethod
	}
	acc, code, err := p.repo.CreateAccount(chCode, req.Account, req.OpenID, req.Nickname, req.Password, req.ServerID, req.Channel, req.White, req.ClientInfo)
	if code != store.ErrCodeOK {
		return &CreateAccountResp{Code: code}, err
	}
	meta, _ := p.repo.GetMeta(p.projectID)
	token := ""
	if meta != nil {
		token, _ = SignToken(meta, acc.UID)
	}
	if req.Reason != "" {
		_ = p.repo.AppendAuditLog(store.AuditLog{
			Time: store.FormatStamp(time.Now()), Type: store.OpAccountCreate, Target: fmt.Sprint(acc.UID),
			Params: map[string]any{"channel": chCode, "server": acc.ServerId, "account": acc.Account}, Reason: req.Reason,
		})
	}
	return &CreateAccountResp{Code: store.ErrCodeOK, Account: acc, Token: token}, nil
}

func (p *ProjectActor) onLogin(msg interface{}) (interface{}, error) {
	req := msg.(*LoginReq)
	if req.ServerID == 0 {
		return &LoginResp{Code: store.ErrCodeParam, Reason: store.ResultServerRequired}, nil
	}
	servers, access := p.serverAccess(req.ServerID)
	if access != store.ErrCodeOK {
		return &LoginResp{Code: access}, nil
	}
	provider, chCfg, err := p.authProvider(req.ChannelCode, req.ClientInfo)
	if err != nil {
		return &LoginResp{Code: store.ErrCodeUnauthorized, Reason: store.ResultChannelUnavailable}, nil
	}
	ident, err := provider.AuthLogin(context.Background(), chCfg, channel.LoginPayload{
		ChannelCode: provider.Code(), Account: req.Account, Password: req.Password,
		Code: req.Code, OpenID: req.OpenID, Nickname: req.Nickname, ServerID: req.ServerID, Extra: req.Extra,
	})
	if err != nil {
		return &LoginResp{Code: store.ErrCodeUnauthorized, Reason: store.ResultInvalidCredential}, nil
	}

	acc, err := p.repo.FindAccount(ident.ChannelCode, ident.Account, req.ServerID)
	if errors.Is(err, ErrNotFound) {
		if !ident.AutoRegister {
			return &LoginResp{Code: store.ErrCodeAccountNotFound, Reason: store.ResultAccountMissing}, nil
		}
		created, code, createErr := p.repo.CreateAccount(ident.ChannelCode, ident.Account, ident.OpenID, ident.Nickname, "", req.ServerID, ident.ChannelMethod, false, req.ClientInfo)
		if code != store.ErrCodeOK || createErr != nil {
			return &LoginResp{Code: code}, nil
		}
		acc = created
	} else if err != nil {
		return &LoginResp{Code: store.ErrCodeInternal}, err
	}

	if ident.VerifyPassword {
		if acc.PasswordHash == "" {
			return &LoginResp{Code: store.ErrCodeWrongPassword}, nil
		}
		if err := bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte(req.Password)); err != nil {
			if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
				return &LoginResp{Code: store.ErrCodeWrongPassword, Reason: store.ResultWrongPassword}, nil
			}
			return &LoginResp{Code: store.ErrCodeInternal}, err
		}
	}

	meta, err := p.repo.GetMeta(p.projectID)
	if err != nil {
		return &LoginResp{Code: store.ErrCodeInternal}, err
	}

	why := CheckDenied(meta, servers, acc)
	now := store.FormatStamp(time.Now())
	result := store.ResultLoginSuccess
	if why != "" {
		result = why
	}
	_ = p.repo.AppendLoginEvent(store.LoginEvent{
		Time: now, UID: acc.UID, SID: acc.ServerId, Account: acc.Account,
		Channel: acc.Channel, ChannelCode: acc.ChannelCode, Result: result, ClientInfo: req.ClientInfo,
	})
	if why != "" {
		return &LoginResp{Code: store.ErrCodeUnauthorized, ChannelCode: acc.ChannelCode, Reason: why}, nil
	}
	_ = p.repo.MarkAccountLogin(acc.UID, true, now)
	token, err := SignToken(meta, acc.UID)
	if err != nil {
		return &LoginResp{Code: store.ErrCodeInternal}, err
	}
	return &LoginResp{
		Code: store.ErrCodeOK, UID: acc.UID, Token: token,
		ServerID: acc.ServerId, ChannelCode: acc.ChannelCode, OpenID: acc.OpenID,
	}, nil
}

func (p *ProjectActor) onVerifyToken(msg interface{}) (interface{}, error) {
	req := msg.(*VerifyTokenReq)
	meta, err := p.repo.GetMeta(p.projectID)
	if err != nil {
		return &VerifyTokenResp{Valid: false, Code: store.ErrCodeInternal}, err
	}
	uid, err := VerifyToken(meta, req.Token)
	if err != nil {
		return &VerifyTokenResp{Valid: false, Code: store.ErrCodeInvalidToken}, nil
	}
	return &VerifyTokenResp{Valid: true, UID: uid, Code: store.ErrCodeOK}, nil
}

func (p *ProjectActor) onGetServerAccounts(msg interface{}) (interface{}, error) {
	req := msg.(*GetServerAccountsReq)
	provider, cfg, err := p.authProvider(req.ChannelCode, nil)
	if err != nil {
		tlog.Warn("[platform/auth] project=%s GetServerAccounts rejected by authProvider: channel=%q err=%v", p.projectID, req.ChannelCode, err)
		return nil, nil
	}
	account := req.Account
	if !provider.UsesLocalAccount() {
		ident, err := provider.AuthLogin(context.Background(), cfg, channel.LoginPayload{Code: req.Code})
		if err != nil {
			tlog.Warn("[platform/auth] project=%s GetServerAccounts rejected by AuthLogin: channel=%s err=%v", p.projectID, provider.Code(), err)
			return nil, nil
		}
		account = ident.Account
	}
	if account == "" {
		tlog.Warn("[platform/auth] project=%s GetServerAccounts rejected: empty account channel=%s", p.projectID, provider.Code())
		return nil, nil
	}
	return p.repo.GetServerAccounts(provider.Code(), account)
}

func (p *ProjectActor) onBulkAccounts(msg interface{}) (interface{}, error) {
	req := msg.(*BulkAccountsReq)
	if !req.Action.IsBulkAction() {
		return 0, ErrInvalidParam
	}
	n, err := p.repo.BulkUpdateAccounts(req.UIDs, req.Action)
	if err != nil {
		return 0, err
	}
	_ = p.repo.AppendAuditLog(store.AuditLog{
		Time: store.FormatStamp(time.Now()), Type: req.Action, Target: fmt.Sprint(n),
		Reason: req.Reason,
	})
	return n, nil
}

func (p *ProjectActor) onSimulateLogin(msg interface{}) (interface{}, error) {
	req := msg.(*SimulateLoginReq)
	return p.repo.SimulateLogin(req.UID)
}
