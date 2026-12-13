package internal

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/gogu-x/platform/store"
)

// DefaultProvider implements the local development / default official channel
// using account+password authentication and standard HTTP payment confirmation.
type DefaultProvider struct{}

func NewDefaultProvider() *DefaultProvider { return &DefaultProvider{} }

func (p *DefaultProvider) Code() string           { return store.DefaultChannelCode }
func (p *DefaultProvider) UsesLocalAccount() bool { return true }

// Local accounts work without a channel record. Login restrictions are
// evaluated against the stored account's method after password verification.
func (p *DefaultProvider) CheckAuth(*store.ChannelConfig, func() (*store.ProjectMeta, error)) error {
	return nil
}

func (p *DefaultProvider) AuthLogin(_ context.Context, _ *store.ChannelConfig, req LoginPayload) (*AuthIdentity, error) {
	acc := strings.TrimSpace(req.Account)
	if acc == "" || req.Password == "" {
		return nil, fmt.Errorf("%w: account and password are required", ErrInvalidCredential)
	}
	nick := strings.TrimSpace(req.Nickname)
	if nick == "" {
		nick = acc
	}
	return &AuthIdentity{
		ChannelCode:    p.Code(),
		ChannelMethod:  store.LoginPassword,
		Account:        acc,
		Nickname:       nick,
		VerifyPassword: true,
		AutoRegister:   false,
	}, nil
}

func (p *DefaultProvider) CreatePayment(_ context.Context, cfg *store.ChannelConfig, req PaymentCreateReq) (*PaymentCreateResp, error) {
	notifyURL := ExtraValue(cfg, "payCallback")
	return &PaymentCreateResp{
		ChannelOrderID: "def_" + req.OrderID,
		PayParams: map[string]string{
			"channel":    p.Code(),
			"order_id":   req.OrderID,
			"product_id": req.ProductID,
			"amount":     fmt.Sprintf("%d", req.Amount),
			"notify_url": notifyURL,
		},
	}, nil
}

func (p *DefaultProvider) VerifyPaymentWebhook(_ context.Context, cfg *store.ChannelConfig, req PaymentWebhookReq) (*PaymentWebhookResult, error) {
	orderID := strings.TrimSpace(req.OrderID)
	if orderID == "" {
		orderID = strings.TrimSpace(req.Query["order_id"])
	}
	if orderID == "" {
		return nil, fmt.Errorf("%w: order_id is required", ErrInvalidCredential)
	}
	if secret := ExtraValue(cfg, "paySecret"); secret != "" {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(orderID))
		expected := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(expected), []byte(req.Signature)) {
			return nil, ErrInvalidSignature
		}
	}
	return &PaymentWebhookResult{
		OrderID:        orderID,
		ChannelOrderID: "def_" + orderID,
		Paid:           true,
	}, nil
}
