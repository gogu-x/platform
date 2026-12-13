package internal

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gogu-x/platform/store"
)

type wxTransport func(*http.Request) (*http.Response, error)

func (f wxTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestProviderAuthRequirements(t *testing.T) {
	repo := NewMemoryRepository()
	if err := repo.Init("test", "test"); err != nil {
		t.Fatal(err)
	}
	p := &ProjectActor{projectID: "test", repo: repo}
	local, _, err := p.authProvider("", nil)
	if err != nil || !local.UsesLocalAccount() {
		t.Fatal("local registration must work without channel configuration")
	}
	repo.channels[local.Code()] = store.ChannelConfig{Enabled: false}
	if _, _, err := p.authProvider("", nil); err == nil {
		t.Fatal("explicitly disabled local channel was accepted")
	}
	repo.channels["vx"] = store.ChannelConfig{Code: "vx", Enabled: true}
	for _, switches := range [][]bool{nil, {true, true}, {true, true, false}} {
		repo.meta.Login = switches
		if _, _, err := p.authProvider("vx", nil); err == nil {
			t.Fatalf("accepted missing or disabled login method: %v", switches)
		}
	}
	repo.meta.Login = []bool{true, true, true}
	repo.meta.Enabled = false
	if _, _, err := p.authProvider("vx", nil); err == nil {
		t.Fatal("accepted disabled project")
	}
	repo.meta.Enabled = true
	vx, _, err := p.authProvider("vx", nil)
	if err != nil || vx.UsesLocalAccount() {
		t.Fatal("enabled vx must require a verified identity")
	}
}

// TestZoneAdmission 验证平台仅校验 serverID 非零，不依赖平台侧区服开服目录拦截注册/登录。
func TestZoneAdmission(t *testing.T) {
	repo := NewMemoryRepository()
	if err := repo.Init("test", "test"); err != nil {
		t.Fatal(err)
	}
	p := &ProjectActor{projectID: "test", repo: repo}
	v, _ := p.onLogin(&LoginReq{ServerID: 0})
	a, _ := p.onCreateAccount(&CreateAccountReq{ServerID: 0})
	if v.(*LoginResp).Code != store.ErrCodeParam || a.(*CreateAccountResp).Code != store.ErrCodeParam {
		t.Fatalf("zero serverId should return ErrCodeParam")
	}
	a2, _ := p.onCreateAccount(&CreateAccountReq{Account: "u1", Password: "pw", ServerID: 2})
	if a2.(*CreateAccountResp).Code != store.ErrCodeOK {
		t.Fatalf("unlisted serverId should be allowed by platform, got %v", a2.(*CreateAccountResp).Code)
	}
}

func TestChannelAuth(t *testing.T) {
	repo := NewMemoryRepository()
	if err := repo.Init("test", "test"); err != nil {
		t.Fatal(err)
	}
	p := &ProjectActor{projectID: "test", repo: repo}
	repo.servers[1] = store.Server{ID: 1, Open: true}
	info := &store.ClientInfo{Channel: "vx"}
	login := func(code string) *LoginResp {
		v, err := p.onLogin(&LoginReq{ClientInfo: info, Account: "guest", Password: "pw", ServerID: 1, Code: code, OpenID: "untrusted"})
		if err != nil {
			t.Fatal(err)
		}
		return v.(*LoginResp)
	}
	register := func(code string) *CreateAccountResp {
		v, err := p.onCreateAccount(&CreateAccountReq{ClientInfo: info, Account: "guest", Password: "pw", ServerID: 1, Code: code, OpenID: "untrusted"})
		if err != nil {
			t.Fatal(err)
		}
		return v.(*CreateAccountResp)
	}
	if register("").Code != store.ErrCodeUnauthorized || login("").Code != store.ErrCodeUnauthorized {
		t.Fatal("accepted disabled vx")
	}
	repo.meta.Login[2] = true
	if register("reg").Code != store.ErrCodeUnauthorized || login("login").Code != store.ErrCodeUnauthorized {
		t.Fatal("accepted missing channel")
	}
	cfg := store.ChannelConfig{Code: "vx", Extras: []store.ChannelExtra{{Key: "wxAppId", Value: "wxTest"}}}
	repo.channels["vx"] = cfg
	if login("login").Code != store.ErrCodeUnauthorized {
		t.Fatal("accepted disabled channel")
	}
	cfg.Enabled = true
	repo.channels["vx"] = cfg
	if login("login").Code != store.ErrCodeUnauthorized {
		t.Fatal("accepted missing secret")
	}
	cfg.Extras = append(cfg.Extras, store.ChannelExtra{Key: "wxAppSecret", Value: "test-only"})
	repo.channels["vx"] = cfg
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = wxTransport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if r.URL.Host != "api.weixin.qq.com" || r.URL.Path != "/sns/jscode2session" || q.Get("grant_type") != "authorization_code" || q.Get("appid") != "wxTest" || q.Get("secret") != "test-only" {
			t.Fatal("invalid exchange")
		}
		body := `{"openid":"verified-user"}`
		if q.Get("js_code") == "bad" {
			body = `{"errcode":40029}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	if login("").Code == store.ErrCodeOK || register("bad").Code == store.ErrCodeOK || login("bad").Code == store.ErrCodeOK || len(repo.accounts) != 0 {
		t.Fatal("unverified access")
	}
	created := register("first")
	if created.Code != store.ErrCodeOK || created.Account.Account != "vx_verified-user" || created.Account.PasswordHash != "" || created.Account.ChannelCode != "vx" {
		t.Fatal("bad registration")
	}
	ack := login("second")
	if ack.Code != store.ErrCodeOK || ack.UID != created.Account.UID {
		t.Fatal("identity changed")
	}
	v, err := p.onGetServerAccounts(&GetServerAccountsReq{ChannelCode: "vx", Account: "guest", Code: "third"})
	if err != nil || len(v.([]store.ServerAccountItem)) != 1 {
		t.Fatal("server lookup failed")
	}
	info.Channel = "unsupported"
	if login("test").Code == store.ErrCodeOK || register("").Code == store.ErrCodeOK {
		t.Fatal("unsupported provider accepted")
	}
	info.Channel = "default"
	if register("").Code != store.ErrCodeOK || login("").Code != store.ErrCodeOK {
		t.Fatal("password auth failed")
	}
	info = nil
	if login("").Code != store.ErrCodeOK {
		t.Fatal("legacy login failed")
	}
}
