package internal

import (
	"context"
	"errors"

	"github.com/gogu-x/platform/store"
)

var (
	ErrUnsupportedChannel = errors.New("unsupported channel")
	ErrInvalidCredential  = errors.New("invalid channel credential")
	ErrInvalidSignature   = errors.New("invalid channel payment signature")
)

// LoginPayload carries channel-specific login credentials reported by the game client.
type LoginPayload struct {
	ChannelCode string            `json:"channel"`
	Account     string            `json:"account"`
	Password    string            `json:"password"`
	Code        string            `json:"code"`    // e.g. WeChat wx.login() js_code
	OpenID      string            `json:"open_id"` // optional pre-resolved channel openid
	Nickname    string            `json:"nickname"`
	ServerID    uint32            `json:"server_id"`
	Extra       map[string]string `json:"extra"`
}

// AuthIdentity is the normalized account identity returned by a channel Provider after authentication.
type AuthIdentity struct {
	ChannelCode    string
	ChannelMethod  int    // maps to project login switch index (0: password, 1: guest, 2: wechat)
	Account        string // unique account key within (channel_code, server_id)
	OpenID         string // external channel user identifier
	Nickname       string
	VerifyPassword bool // true for password-based channels (default)
	AutoRegister   bool // true for OAuth/MiniGame channels (vx) that auto-create platform accounts on first login
}

// PaymentCreateReq carries inputs for creating a channel-specific payment order.
type PaymentCreateReq struct {
	ProjectID string
	OrderID   string
	UID       uint64
	ServerID  string
	ProductID string
	Amount    int64
	OpenID    string
	Extra     map[string]string
}

// PaymentCreateResp carries channel-specific payment parameters returned to the client.
type PaymentCreateResp struct {
	ChannelOrderID string            `json:"channel_order_id,omitempty"`
	PayParams      map[string]string `json:"pay_params"`
}

// PaymentWebhookReq carries raw callback inputs from a channel's payment server.
type PaymentWebhookReq struct {
	OrderID   string
	Signature string
	Timestamp string
	Body      []byte
	Query     map[string]string
	Headers   map[string]string
}

// PaymentWebhookResult is returned after a channel Provider verifies a payment callback.
type PaymentWebhookResult struct {
	OrderID        string
	ChannelOrderID string
	Paid           bool
}

// Provider defines the per-channel actions (login/auth and payment) that each channel must implement.
type Provider interface {
	Code() string
	// CheckAuth validates provider requirements before any identity lookup.
	// Providers that need project settings load them on demand.
	CheckAuth(cfg *store.ChannelConfig, loadMeta func() (*store.ProjectMeta, error)) error
	// UsesLocalAccount allows registration and server lookup by account name.
	// Otherwise both operations require a verified AuthLogin identity.
	UsesLocalAccount() bool
	AuthLogin(ctx context.Context, cfg *store.ChannelConfig, req LoginPayload) (*AuthIdentity, error)
	CreatePayment(ctx context.Context, cfg *store.ChannelConfig, req PaymentCreateReq) (*PaymentCreateResp, error)
	VerifyPaymentWebhook(ctx context.Context, cfg *store.ChannelConfig, req PaymentWebhookReq) (*PaymentWebhookResult, error)
}

// ExtraValue reads a key from a channel's custom KV configuration.
func ExtraValue(cfg *store.ChannelConfig, key string) string {
	if cfg == nil {
		return ""
	}
	for _, item := range cfg.Extras {
		if item.Key == key {
			return item.Value
		}
	}
	return ""
}
