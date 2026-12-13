package internal

import (
	"fmt"
	"time"

	"github.com/gogu-x/platform/channel"
	"github.com/gogu-x/platform/store"
)

func (p *ProjectActor) registerConfigRoutes() {
	p.register(&GetSnapshotReq{}, p.onGetSnapshot)
	p.register(&GetMetaReq{}, p.onGetMeta)
	p.register(&UpdateAuthReq{}, p.onUpdateAuth)
	p.register(&RotateSecretReq{}, p.onRotateSecret)

	p.register(&UpsertChannelReq{}, p.onUpsertChannel)
	p.register(&GetChannelReq{}, p.onGetChannel)
	p.register(&UpdateLoginMethodReq{}, p.onUpdateLoginMethod)
	p.register(&UpdateRuleReq{}, p.onUpdateRule)
}

func (p *ProjectActor) onGetSnapshot(_ interface{}) (interface{}, error) {
	snapshot, err := p.repo.GetSnapshot(p.projectID)
	if err != nil {
		return nil, err
	}
	snapshot.ProviderCodes = channel.DefaultRegistry().Codes()
	return snapshot, nil
}

func (p *ProjectActor) onGetMeta(_ interface{}) (interface{}, error) {
	return p.repo.GetMeta(p.projectID)
}

func (p *ProjectActor) onUpdateAuth(msg interface{}) (interface{}, error) {
	req := msg.(*UpdateAuthReq)
	meta, err := p.repo.GetMeta(p.projectID)
	if err != nil {
		return nil, err
	}
	meta.Auth.SignAlgo = req.SignAlgo
	meta.Auth.TokenTTL = req.TokenTTL
	meta.Auth.RequirePlatformAccount = req.RequirePlatformAccount
	meta.Auth.LoginEndpoint = req.LoginEndpoint
	meta.Auth.VerifyEndpoint = req.VerifyEndpoint
	meta.Auth.CallbackURL = req.CallbackURL
	if req.IPWhitelist == nil {
		req.IPWhitelist = []string{}
	}
	meta.Auth.IPWhitelist = req.IPWhitelist
	if err := p.repo.SaveMeta(meta); err != nil {
		return nil, err
	}
	_ = p.repo.AppendAuditLog(store.AuditLog{
		Time: store.FormatStamp(time.Now()), Type: store.OpAuthUpdate, Target: p.projectID,
		Params: map[string]any{"algorithm": req.SignAlgo, "ttl": req.TokenTTL}, Reason: req.Reason,
	})
	return meta, nil
}

func (p *ProjectActor) onRotateSecret(msg interface{}) (interface{}, error) {
	req := msg.(*RotateSecretReq)
	meta, err := p.repo.GetMeta(p.projectID)
	if err != nil {
		return nil, err
	}
	meta.Auth.AppSecret = "sk_" + p.projectID + "_" + store.RandomHex(12)
	meta.Auth.SecretUpdatedAt = store.FormatStamp(time.Now())
	if err := p.repo.SaveMeta(meta); err != nil {
		return nil, err
	}
	_ = p.repo.AppendAuditLog(store.AuditLog{
		Time: store.FormatStamp(time.Now()), Type: store.OpSecretRotate, Target: p.projectID,
		Reason: req.Reason,
	})
	return meta, nil
}

func (p *ProjectActor) onUpsertChannel(msg interface{}) (interface{}, error) {
	req := msg.(*UpsertChannelReq)
	req.Channel.Code = store.CanonicalChannelCode(req.Channel.Code)
	if err := ValidateChannel(req.Channel); err != nil {
		return store.ChannelConfig{}, err
	}
	if req.CreateOnly {
		if _, err := channel.DefaultRegistry().Resolve(req.Channel.Code); err != nil {
			return store.ChannelConfig{}, fmt.Errorf("%w: %v", ErrInvalidParam, err)
		}
	}
	req.Channel.UpdatedAt = store.FormatStamp(time.Now())
	if err := p.repo.UpsertChannel(req.Channel, req.CreateOnly); err != nil {
		return store.ChannelConfig{}, err
	}
	op := store.OpChannelUpdate
	if req.CreateOnly {
		op = store.OpChannelCreate
	}
	_ = p.repo.AppendAuditLog(store.AuditLog{
		Time: store.FormatStamp(time.Now()), Type: op, Target: req.Channel.Code,
		Params: map[string]any{"name": req.Channel.Name, "version": req.Channel.Version, "extras": len(req.Channel.Extras)}, Reason: req.Reason,
	})
	return req.Channel, nil
}

func (p *ProjectActor) onGetChannel(msg interface{}) (interface{}, error) {
	req := msg.(*GetChannelReq)
	return p.repo.GetChannel(req.Code)
}

func (p *ProjectActor) onUpdateLoginMethod(msg interface{}) (interface{}, error) {
	req := msg.(*UpdateLoginMethodReq)
	meta, err := p.repo.GetMeta(p.projectID)
	if err != nil {
		return nil, err
	}
	if req.Index < 0 || req.Index >= len(meta.Login) {
		return nil, fmt.Errorf("%w: login method index %d", ErrInvalidParam, req.Index)
	}
	meta.Login[req.Index] = req.On

	if err := p.repo.SaveMeta(meta); err != nil {
		return nil, err
	}
	_ = p.repo.AppendAuditLog(store.AuditLog{
		Time: store.FormatStamp(time.Now()), Type: store.OpLoginMethodUpdate, Target: fmt.Sprint(req.Index),
		Params: map[string]any{"enabled": req.On}, Reason: req.Reason,
	})
	return meta, nil
}

func (p *ProjectActor) onUpdateRule(msg interface{}) (interface{}, error) {
	req := msg.(*UpdateRuleReq)
	meta, err := p.repo.GetMeta(p.projectID)
	if err != nil {
		return nil, err
	}
	if req.Rule < store.RuleOpen || req.Rule > store.RulePaused {
		return nil, ErrInvalidParam
	}
	meta.Rule = req.Rule
	if err := p.repo.SaveMeta(meta); err != nil {
		return nil, err
	}
	_ = p.repo.AppendAuditLog(store.AuditLog{
		Time: store.FormatStamp(time.Now()), Type: store.OpRuleUpdate, Target: p.projectID,
		Params: map[string]any{"rule": req.Rule}, Reason: req.Reason,
	})
	return meta, nil
}
