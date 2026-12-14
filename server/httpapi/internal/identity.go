package internal

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogu-x/platform/conf"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

// 管理账号独立于游戏账号。用户名是不可变主键。
type administrator struct {
	Username    string   `json:"username" bson:"_id"`
	Hash        string   `json:"-" bson:"hash"`
	Admin       bool     `json:"admin"`
	Disabled    bool     `json:"disabled"`
	PF          []string `json:"pf"`
	Operators   []string `json:"operators"`
	Approvers   []string `json:"approvers"`
	OpsProjects []string `json:"project_ids" bson:"project_ids"`
	Permissions []string `json:"permissions"`
}

type grant struct {
	User, Root, App, Project string
	CenterURL                string
	Deadline                 time.Time
	Ticket                   bool
}

type exchangeResult struct {
	Token     string
	CenterURL string
}
type identity struct {
	mu       sync.Mutex
	accounts map[string]administrator
	sessions map[string]grant
	save     func(context.Context, administrator, bool) error
	opsKey   string
	attempts map[string]attempt
}
type attempt struct {
	count int
	until time.Time
}

// newIdentity 创建单实例会话表。重启后所有系统需要重新登录。
func newIdentity() *identity {
	return &identity{accounts: map[string]administrator{}, sessions: map[string]grant{}, attempts: map[string]attempt{}}
}

// ConnectIdentity 加载项目中心管理员，仅在空库时初始化。
func (s *Server) ConnectIdentity(ctx context.Context, client *mongo.Client) error {
	h := s.identity
	h.opsKey = os.Getenv("CENTER_OPS_SERVICE_KEY")
	col := client.Database("platform_directory").Collection("administrators")
	cur, err := col.Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	var users []administrator
	if err = cur.All(ctx, &users); err != nil {
		return err
	}
	for _, u := range users {
		h.accounts[u.Username] = u
	}
	h.save = func(ctx context.Context, u administrator, create bool) error {
		if create {
			_, err := col.InsertOne(ctx, u)
			return err
		}
		r, err := col.ReplaceOne(ctx, bson.M{"_id": u.Username}, u)
		if err == nil && r.MatchedCount != 1 {
			return errors.New("administrator not found")
		}
		return err
	}
	return h.bootstrap(ctx, conf.AdminUsername, conf.AdminPassword)
}

// bootstrap 仅在管理员集合为空时应用启动参数。
func (h *identity) bootstrap(ctx context.Context, username, pass string) error {
	if len(h.accounts) > 0 {
		return nil
	}
	if !accountName.MatchString(username) {
		return errors.New("--admin-username 需为 3–64 位字母、数字、点、下划线或短横线")
	}
	if len(pass) < 12 || len(pass) > 72 {
		return errors.New("首次启动请通过 --admin-password 设置 12–72 字节的初始密码")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := administrator{Username: username, Hash: string(hash), Admin: true}
	if err = h.save(ctx, u, true); err != nil {
		return err
	}
	h.accounts[u.Username] = u
	return nil
}

// allowed 分开校验账号管理、运维及游戏项目权限。
func (u administrator) allowed(app, pid string) bool {
	if u.Disabled || u.Username == "" {
		return false
	}
	switch app {
	case "center":
		return pid == ""
	case "ops":
		return pid == "" && (u.Admin || len(u.Permissions) > 0)
	case "pf":
		return pid != "" && (u.Admin || slices.Contains(u.PF, pid))
	case "gmt":
		return pid != "" && (u.Admin || slices.Contains(u.Operators, pid) || slices.Contains(u.Approvers, pid))
	}
	return false
}

// issue 仅在持锁时调用。子会话不能延长中心会话的期限。
func (h *identity) issue(g grant) string {
	var entropy [32]byte
	rand.Read(entropy[:])
	key := hex.EncodeToString(entropy[:])
	if g.Root == "" {
		g.Root = key
	}
	h.sessions[key] = g
	return key
}

// resolve 绑定系统与项目，票据在兑换后立即销毁。
func (h *identity) resolve(key, app, pid string, exchange bool) (administrator, exchangeResult, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	g, ok := h.sessions[key]
	u := h.accounts[g.User]
	if !ok || g.App != app || g.Project != pid || g.Ticket != exchange || time.Now().After(g.Deadline) || !u.allowed(app, pid) {
		return administrator{}, exchangeResult{}, false
	}
	if !exchange {
		return u, exchangeResult{}, true
	}
	delete(h.sessions, key)
	root, ok := h.sessions[g.Root]
	if !ok || time.Now().After(root.Deadline) {
		return administrator{}, exchangeResult{}, false
	}
	result := exchangeResult{CenterURL: g.CenterURL}
	g.CenterURL = ""
	g.Ticket = false
	g.Deadline = root.Deadline
	result.Token = h.issue(g)
	return u, result, true
}

// centerAuth 只允许中心主会话访问目录和用户管理。
func (s *Server) centerAuth(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, _, ok := s.identity.resolve(extractBearerToken(c), "center", "", false)
		if !ok {
			c.AbortWithStatus(401)
			return
		}
		if admin && !u.Admin {
			c.AbortWithStatus(403)
			return
		}
		c.Set("administrator", u)
		c.Next()
	}
}

// registerIdentity 集中注册管理账号和各系统的会话接口。
func (s *Server) registerIdentity(api *gin.RouterGroup) {
	r := api.Group("/sso")
	r.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65536)
		c.Next()
	})
	r.POST("/login", s.loginCenter)
	r.GET("/me", s.centerAuth(false), func(c *gin.Context) { c.JSON(200, c.MustGet("administrator")) })
	r.POST("/logout", s.centerAuth(false), func(c *gin.Context) {
		h := s.identity
		h.mu.Lock()
		defer h.mu.Unlock()
		for k, g := range h.sessions {
			if g.Root == extractBearerToken(c) {
				delete(h.sessions, k)
			}
		}
		c.Status(204)
	})
	r.GET("/users", s.centerAuth(true), func(c *gin.Context) {
		h := s.identity
		h.mu.Lock()
		defer h.mu.Unlock()
		list := make([]administrator, 0, len(h.accounts))
		for _, u := range h.accounts {
			list = append(list, u)
		}
		c.JSON(200, list)
	})
	r.POST("/users", s.centerAuth(true), s.saveAdministrator)
	r.PUT("/users/:username", s.centerAuth(true), s.saveAdministrator)
	r.POST("/ticket", s.centerAuth(false), s.issueTicket)
	r.POST("/exchange", s.checkSession)
	r.POST("/verify", s.checkSession)
	r.GET("/ops-user/:username", s.opsOperator)
}

var accountName = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,64}$`)

// loginCenter 密码只在项目中心验证，登录失败统一返回未授权。
func (s *Server) loginCenter(c *gin.Context) {
	var in struct{ Username, Password string }
	if c.ShouldBindJSON(&in) != nil || !accountName.MatchString(in.Username) || len(in.Password) > 72 {
		c.Status(401)
		return
	}
	h := s.identity
	now := time.Now()
	h.mu.Lock()
	for k, g := range h.sessions {
		if !g.Deadline.After(now) {
			delete(h.sessions, k)
		}
	}
	for k, a := range h.attempts {
		if !a.until.After(now) {
			delete(h.attempts, k)
		}
	}
	u, found := h.accounts[in.Username]
	if !found {
		h.mu.Unlock()
		c.Status(401)
		return
	}
	a := h.attempts[in.Username]
	if a.count >= 10 {
		h.mu.Unlock()
		c.Status(429)
		return
	}
	if a.count == 0 {
		a.until = now.Add(time.Minute)
	}
	a.count++
	h.attempts[in.Username] = a
	h.mu.Unlock()
	if bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(in.Password)) != nil {
		c.Status(401)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	current := h.accounts[u.Username]
	if current.Hash != u.Hash || current.Disabled {
		c.Status(401)
		return
	}
	delete(h.attempts, u.Username)
	token := h.issue(grant{User: u.Username, App: "center", Deadline: now.Add(8 * time.Hour)})
	c.JSON(200, gin.H{"token": token, "user": current})
}

// saveAdministrator 新建、重置密码、停用或调整权限时撤销原有会话。
func (s *Server) saveAdministrator(c *gin.Context) {
	var in struct {
		administrator
		Password string `json:"password"`
	}
	if c.ShouldBindJSON(&in) != nil || !accountName.MatchString(in.Username) {
		c.Status(400)
		return
	}
	create := c.Request.Method == "POST"
	self := c.MustGet("administrator").(administrator)
	if !create && (in.Username != c.Param("username") || in.Username == self.Username && (in.Disabled || !in.Admin)) {
		c.Status(403)
		return
	}
	for _, id := range in.Operators {
		if slices.Contains(in.Approvers, id) {
			c.Status(400)
			return
		}
	}
	for _, ids := range [][]string{in.PF, in.Operators, in.Approvers} {
		for _, id := range ids {
			if !s.isGameProject(id) || id != strings.ToUpper(id) {
				c.Status(400)
				return
			}
		}
	}
	if create || in.Password != "" {
		if len(in.Password) < 12 || len(in.Password) > 72 {
			c.Status(400)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			c.Status(500)
			return
		}
		in.Hash = string(hash)
	}
	h := s.identity
	h.mu.Lock()
	defer h.mu.Unlock()
	old, exists := h.accounts[in.Username]
	if create == exists {
		c.Status(409)
		return
	}
	if in.Hash == "" {
		in.Hash = old.Hash
	}
	if h.save != nil {
		if err := h.save(c.Request.Context(), in.administrator, create); err != nil {
			c.Status(503)
			return
		}
	}
	h.accounts[in.Username] = in.administrator
	for k, g := range h.sessions {
		if g.User == in.Username {
			delete(h.sessions, k)
		}
	}
	c.JSON(200, in.administrator)
}

// 只将签票页面的 HTTP(S) 源用作返回链接，不接受请求体中的跳转地址。
func centerOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || raw != u.Scheme+"://"+u.Host {
		return ""
	}
	return raw
}

// issueTicket 只发放 30 秒有效的一次性、单系统、单项目票据。
func (s *Server) issueTicket(c *gin.Context) {
	var in struct{ App, Project string }
	u := c.MustGet("administrator").(administrator)
	if c.ShouldBindJSON(&in) != nil || in.App == "center" || !u.allowed(in.App, in.Project) || in.Project != "" && !s.isGameProject(in.Project) {
		c.Status(403)
		return
	}
	h := s.identity
	h.mu.Lock()
	defer h.mu.Unlock()
	root := extractBearerToken(c)
	if _, ok := h.sessions[root]; !ok {
		c.Status(401)
		return
	}
	for k, g := range h.sessions {
		if g.Ticket && time.Now().After(g.Deadline) {
			delete(h.sessions, k)
		}
	}
	ticket := grant{User: u.Username, Root: root, App: in.App, Project: in.Project, Ticket: true, Deadline: time.Now().Add(30 * time.Second)}
	if in.App == "ops" {
		ticket.CenterURL = centerOrigin(c.GetHeader("Origin"))
	}
	code := h.issue(ticket)
	c.JSON(200, gin.H{"code": code})
}

// appIdentity 仅向业务系统提供本系统所需权限。
func appIdentity(u administrator, app, pid string) gin.H {
	role := "user"
	if u.Admin {
		role = "admin"
	}
	result := gin.H{"id": u.Username, "username": u.Username, "role": role}
	if app == "ops" {
		result["project_ids"] = u.OpsProjects
		result["permissions"] = u.Permissions
	}
	if app == "gmt" {
		result["approver"] = slices.Contains(u.Approvers, pid)
	}
	return result
}

// checkSession 子系统不能用中心主令牌代替授权票据。
func (s *Server) checkSession(c *gin.Context) {
	var in struct{ App, Project string }
	if c.ShouldBindJSON(&in) != nil || in.App == "center" {
		c.Status(400)
		return
	}
	u, result, ok := s.identity.resolve(extractBearerToken(c), in.App, in.Project, strings.HasSuffix(c.FullPath(), "/exchange"))
	if !ok || in.Project != "" && !s.isGameProject(in.Project) {
		c.Status(401)
		return
	}
	reply := gin.H{"token": result.Token, "user": appIdentity(u, in.App, in.Project)}
	if result.CenterURL != "" {
		reply["center_url"] = result.CenterURL
	}
	c.JSON(200, reply)
}

// opsOperator 自动开服后台任务按执行人重新核对权限，不依赖浏览器会话。
func (s *Server) opsOperator(c *gin.Context) {
	h := s.identity
	if len(h.opsKey) < 32 || subtle.ConstantTimeCompare([]byte(h.opsKey), []byte(extractBearerToken(c))) != 1 {
		c.Status(403)
		return
	}
	h.mu.Lock()
	u := h.accounts[c.Param("username")]
	h.mu.Unlock()
	if !u.allowed("ops", "") {
		c.Status(403)
		return
	}
	c.JSON(200, gin.H{"user": appIdentity(u, "ops", "")})
}
