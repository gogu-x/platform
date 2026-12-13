package internal

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/platform/store"
)

func (s *Server) registerAuthRoutes(r *gin.RouterGroup) {
	authGroup := r.Group("/auth")
	authGroup.POST("/register", s.handleRegister)
	authGroup.POST("/login", s.handleLogin)
	authGroup.POST("/verify", s.handleVerifyToken)
	authGroup.GET("/servers", s.handleGetServerAccounts)
	authGroup.POST("/servers", s.handleGetServerAccounts)

	clientGroup := r.Group("/client")
	clientGroup.GET("/config", s.handleGetClientConfig)

	orderGroup := r.Group("/orders")
	orderGroup.POST("", s.handleCreateOrder)
	orderGroup.GET("/:orderId", s.handleQueryOrder)

	webhookGroup := r.Group("/webhook")
	webhookGroup.POST("/pay", s.handlePayWebhook)
	webhookGroup.POST("/pay/:channel", s.handlePayWebhook)
}

func (s *Server) handleRegister(c *gin.Context) {
	var req store.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": int32(store.ErrCodeParam)})
		return
	}
	v, _ := s.callProject(projectID(c), "", &project.CreateAccountReq{
		Code: req.Code, ClientInfo: req.ClientInfo,
		ChannelCode: req.Channel, Account: req.Account, OpenID: req.OpenID,
		Nickname: req.Nickname, Password: req.Password, ServerID: req.ServerID,
	})
	resp, ok := v.(*project.CreateAccountResp)
	if !ok || resp == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": int32(store.ErrCodeInternal)})
		return
	}
	out := gin.H{
		"code":      int32(resp.Code),
		"server_id": req.ServerID,
		"token":     resp.Token,
	}
	if resp.Account != nil {
		out["uid"] = resp.Account.UID
		out["channel"] = resp.Account.ChannelCode
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleLogin(c *gin.Context) {
	var req store.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": int32(store.ErrCodeParam)})
		return
	}
	v, _ := s.callProject(projectID(c), "", &project.LoginReq{
		ClientInfo:  req.ClientInfo,
		ChannelCode: req.Channel, Account: req.Account, Password: req.Password,
		Code: req.Code, OpenID: req.OpenID, Nickname: req.Nickname,
		ServerID: req.ServerID, Extra: req.Extra,
	})
	resp, ok := v.(*project.LoginResp)
	if !ok || resp == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": int32(store.ErrCodeInternal)})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":      int32(resp.Code),
		"uid":       resp.UID,
		"token":     resp.Token,
		"server_id": resp.ServerID,
		"channel":   resp.ChannelCode,
		"open_id":   resp.OpenID,
		"reason":    resp.Reason,
	})
}

func (s *Server) handleVerifyToken(c *gin.Context) {
	var req store.VerifyTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"valid": false, "code": int32(store.ErrCodeParam)})
		return
	}
	v, _ := s.callProject(projectID(c), "", &project.VerifyTokenReq{Token: req.Token})
	resp, ok := v.(*project.VerifyTokenResp)
	if !ok || resp == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"valid": false, "code": int32(store.ErrCodeInternal)})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"valid": resp.Valid, "uid": resp.UID, "code": int32(resp.Code),
	})
}

func (s *Server) handleGetServerAccounts(c *gin.Context) {
	req := project.GetServerAccountsReq{ChannelCode: c.Query("channel"), Account: strings.TrimSpace(c.Query("account"))}
	if c.Request.Method == http.MethodPost {
		var body struct {
			Channel string `json:"channel"`
			Code    string `json:"code"`
		}
		if c.ShouldBindJSON(&body) != nil || body.Channel == "" || body.Code == "" {
			c.JSON(http.StatusBadRequest, gin.H{"code": store.ErrCodeParam})
			return
		}
		req.ChannelCode, req.Code = body.Channel, body.Code
	} else if req.Account == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": store.ErrCodeParam})
		return
	}
	v, err := s.callProject(projectID(c), "", &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": store.ErrCodeInternal})
		return
	}
	if v == nil {
		c.JSON(http.StatusOK, gin.H{"code": store.ErrCodeUnauthorized})
		return
	}
	accounts, _ := v.([]store.ServerAccountItem)
	items := make([]gin.H, 0, len(accounts))
	for _, a := range accounts {
		items = append(items, gin.H{"server_id": a.ServerID, "uid": a.UID})
	}
	c.JSON(http.StatusOK, gin.H{"code": int32(store.ErrCodeOK), "accounts": items})
}

func (s *Server) handleGetClientConfig(c *gin.Context) {
	pid := projectID(c)
	code := store.NormalizeChannelCode(c.Query("channel"))
	v, err := s.callProject(pid, "", &project.GetChannelReq{Code: code})
	if err != nil {
		respondError(c, err)
		return
	}
	ch := v.(*store.ChannelConfig)
	extras := make(map[string]string, len(ch.Extras))
	for _, e := range ch.Extras {
		if isSecretChannelExtraKey(e.Key) {
			continue
		}
		extras[e.Key] = e.Value
	}
	c.JSON(http.StatusOK, gin.H{
		"project": pid, "channel": ch.Code, "platform": ch.Platform, "enabled": ch.Enabled,
		"version": ch.Version, "minVersion": ch.MinVersion, "cdnUrl": ch.CDNURL,
		"updateUrl": ch.UpdateURL, "reviewMode": ch.ReviewMode, "extras": extras,
	})
}

func isSecretChannelExtraKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	return strings.Contains(lower, "secret") || lower == "wxpaykey"
}

func (s *Server) handleCreateOrder(c *gin.Context) {
	var req store.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.UID == 0 || req.ServerID == "" || req.ProductID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": int32(store.ErrCodeParam)})
		return
	}
	v, err := s.callProject(projectID(c), "", &project.CreateOrderReq{
		UID: req.UID, ServerID: req.ServerID, ProductID: req.ProductID,
		Amount: req.Amount, ChannelCode: req.Channel, Extra: req.Extra,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	resp := v.(*project.CreateOrderResp)
	c.JSON(http.StatusOK, gin.H{
		"code":             int32(store.ErrCodeOK),
		"order_id":         resp.OrderID,
		"channel":          resp.ChannelCode,
		"channel_order_id": resp.ChannelOrderID,
		"pay_params":       resp.PayParams,
	})
}

func (s *Server) handleQueryOrder(c *gin.Context) {
	v, err := s.callProject(projectID(c), "", &project.QueryOrderReq{OrderID: c.Param("orderId")})
	if err != nil {
		if errors.Is(err, project.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"code": int32(store.ErrCodeOrderNotFound)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": int32(store.ErrCodeInternal)})
		return
	}
	o := v.(*store.Order)
	c.JSON(http.StatusOK, gin.H{
		"code":             int32(store.ErrCodeOK),
		"order_id":         o.OrderID,
		"channel":          o.ChannelCode,
		"channel_order_id": o.ChannelOrderID,
		"uid":              o.UID,
		"product_id":       o.ProductID,
		"amount":           o.Amount,
		"server_id":        o.ServerID,
		"status":           int32(o.Status),
		"pay_params":       o.PayParams,
	})
}

func (s *Server) handlePayWebhook(c *gin.Context) {
	body, _ := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	query := make(map[string]string, len(c.Request.URL.Query()))
	for k, vals := range c.Request.URL.Query() {
		if len(vals) > 0 {
			query[k] = vals[0]
		}
	}
	headers := make(map[string]string, len(c.Request.Header))
	for k, vals := range c.Request.Header {
		if len(vals) > 0 {
			headers[k] = vals[0]
		}
	}
	chCode := c.Param("channel")
	if chCode == "" {
		chCode = c.Query("channel")
	}
	sig := c.GetHeader("X-Pay-Signature")
	if sig == "" {
		sig = c.Query("sign")
	}
	v, err := s.callProject(projectID(c), "", &project.DeliverOrderReq{
		ChannelCode: chCode,
		OrderID:     c.Query("order_id"),
		Signature:   sig,
		Timestamp:   c.GetHeader("X-Timestamp"),
		Body:        body,
		Query:       query,
		Headers:     headers,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": int32(store.ErrCodeInternal)})
		return
	}
	code := v.(store.ErrCode)
	status := http.StatusOK
	switch code {
	case store.ErrCodeParam:
		status = http.StatusBadRequest
	case store.ErrCodeUnauthorized:
		status = http.StatusUnauthorized
	case store.ErrCodeOrderNotFound:
		status = http.StatusNotFound
	}
	c.JSON(status, gin.H{"code": int32(code)})
}
