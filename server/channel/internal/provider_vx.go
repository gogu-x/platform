package internal

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gogu-x/platform/store"
)

// VXProvider implements the WeChat MiniGame ("vx") channel:
// - Only a server-verified wx.login code can identify a vx account.
// - Payment via WeChat MiniGame / Midas parameters using the project's vx channel config
// - Webhook signature verification via channel paySecret / wxPayKey
type VXProvider struct {
	transport http.RoundTripper
}

func NewVXProvider() *VXProvider   { return &VXProvider{} }
func (p *VXProvider) Code() string { return "vx" }

func (p *VXProvider) UsesLocalAccount() bool { return false }

func (p *VXProvider) CheckAuth(cfg *store.ChannelConfig, loadMeta func() (*store.ProjectMeta, error)) error {
	if cfg == nil {
		return ErrInvalidCredential
	}
	meta, err := loadMeta()
	if err != nil {
		return err
	}
	if meta == nil || !meta.Enabled || len(meta.Login) <= store.LoginWeChat || !meta.Login[store.LoginWeChat] {
		return ErrInvalidCredential
	}
	return nil
}

func (p *VXProvider) AuthLogin(ctx context.Context, cfg *store.ChannelConfig, req LoginPayload) (*AuthIdentity, error) {
	if cfg == nil || !cfg.Enabled || strings.TrimSpace(req.Code) == "" || len(req.Code) > 512 {
		return nil, ErrInvalidCredential
	}
	appID := strings.TrimSpace(ExtraValue(cfg, "wxAppId"))
	// Never return the secret in channel configuration or snapshots.
	secret := os.Getenv("WX_APP_SECRET_" + appID)
	if appID == "" || secret == "" {
		return nil, ErrInvalidCredential
	}
	q := url.Values{"appid": {appID}, "secret": {secret}, "js_code": {req.Code}, "grant_type": {"authorization_code"}}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.weixin.qq.com/sns/jscode2session?"+q.Encode(), nil)
	if err != nil {
		return nil, ErrInvalidCredential
	}
	client := http.Client{Timeout: 3 * time.Second, Transport: p.transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(r)
	// Transport errors can contain the full URL with credentials.
	if err != nil {
		return nil, ErrInvalidCredential
	}
	defer resp.Body.Close()
	var result struct {
		OpenID  string `json:"openid"`
		ErrCode int    `json:"errcode"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 16384)).Decode(&result) != nil || result.ErrCode != 0 || len(result.OpenID) < 4 {
		return nil, ErrInvalidCredential
	}
	id := result.OpenID
	return &AuthIdentity{ChannelCode: p.Code(), ChannelMethod: store.LoginWeChat, Account: "vx_" + id, OpenID: id, Nickname: "微信玩家_" + id[len(id)-4:], AutoRegister: true}, nil
}

func (p *VXProvider) CreatePayment(_ context.Context, cfg *store.ChannelConfig, req PaymentCreateReq) (*PaymentCreateResp, error) {
	appID := ExtraValue(cfg, "wxAppId")
	offerID := ExtraValue(cfg, "wxOfferId")
	env := ExtraValue(cfg, "wxPayEnv")
	if env == "" {
		env = "0"
	}
	return &PaymentCreateResp{
		ChannelOrderID: "vx_" + req.OrderID,
		PayParams: map[string]string{
			"channel":    p.Code(),
			"app_id":     appID,
			"offer_id":   offerID,
			"env":        env,
			"out_trade":  req.OrderID,
			"open_id":    req.OpenID,
			"product_id": req.ProductID,
			"amount":     fmt.Sprintf("%d", req.Amount),
		},
	}, nil
}

func (p *VXProvider) VerifyPaymentWebhook(_ context.Context, cfg *store.ChannelConfig, req PaymentWebhookReq) (*PaymentWebhookResult, error) {
	orderID := strings.TrimSpace(req.OrderID)
	if orderID == "" {
		orderID = strings.TrimSpace(req.Query["order_id"])
	}
	if orderID == "" {
		return nil, fmt.Errorf("%w: order_id is required", ErrInvalidCredential)
	}
	secret := ExtraValue(cfg, "wxPayKey")
	if secret == "" {
		secret = ExtraValue(cfg, "paySecret")
	}
	if secret != "" {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(orderID))
		expected := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(expected), []byte(req.Signature)) {
			return nil, ErrInvalidSignature
		}
	}
	channelOrderID := strings.TrimSpace(req.Query["transaction_id"])
	if channelOrderID == "" {
		channelOrderID = "vx_" + orderID
	}
	return &PaymentWebhookResult{
		OrderID:        orderID,
		ChannelOrderID: channelOrderID,
		Paid:           true,
	}, nil
}
