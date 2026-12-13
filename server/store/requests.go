package store

// ClientInfo selects an authentication provider. Credentials are never stored here.
type ClientInfo struct {
	Channel string `json:"channel" bson:"channel"`
}

// DirectoryDoc is the MongoDB persistence document for the project center directory.
type DirectoryDoc struct {
	ID         string              `bson:"_id"`
	Categories []DirectoryCategory `bson:"categories"`
	Projects   []DirectoryProject  `bson:"projects"`
}

// HandshakeRequest authenticates a game server, gate, or admin client for a project routing token.
type HandshakeRequest struct {
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
	AppKey    string `json:"app_key"`
	AppSecret string `json:"app_secret"`
	Scope     string `json:"scope"`
}

// HandshakeResponse returns the signed stateless project routing token.
type HandshakeResponse struct {
	OK        bool   `json:"ok"`
	ProjectID string `json:"project_id"`
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"`
}

// RegisterRequest is the HTTP payload for client/gate account registration.
type RegisterRequest struct {
	Code       string      `json:"code"`
	ClientInfo *ClientInfo `json:"client_info,omitempty" bson:"client_info,omitempty"`
	Channel    string      `json:"channel"`
	Account    string      `json:"account"`
	OpenID     string      `json:"open_id"`
	Nickname   string      `json:"nickname"`
	Password   string      `json:"password"`
	ServerID   uint32      `json:"server_id"`
}

// LoginRequest is the HTTP payload for channel-aware client/gate login.
type LoginRequest struct {
	ClientInfo *ClientInfo       `json:"client_info,omitempty" bson:"client_info,omitempty"`
	Channel    string            `json:"channel"`
	Account    string            `json:"account"`
	Password   string            `json:"password"`
	Code       string            `json:"code"`
	OpenID     string            `json:"open_id"`
	Nickname   string            `json:"nickname"`
	ServerID   uint32            `json:"server_id"`
	Extra      map[string]string `json:"extra"`
}

// AuthResponse is the HTTP response for register and login endpoints.
type AuthResponse struct {
	Code     int32  `json:"code"`
	UID      uint64 `json:"uid,omitempty"`
	Token    string `json:"token,omitempty"`
	ServerID uint32 `json:"server_id,omitempty"`
	Channel  string `json:"channel,omitempty"`
	OpenID   string `json:"open_id,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// VerifyTokenRequest is the HTTP payload for verifying a player login token.
type VerifyTokenRequest struct {
	Token string `json:"token"`
}

// VerifyTokenResponse is the HTTP response for verifying a player login token.
type VerifyTokenResponse struct {
	Valid bool   `json:"valid"`
	UID   uint64 `json:"uid"`
	Code  int32  `json:"code"`
}

// ServerAccountItem represents a single server account mapping returned to gate/client.
type ServerAccountItem struct {
	ServerID uint32 `json:"server_id"`
	UID      uint64 `json:"uid"`
}

// ServerAccountsResponse is the HTTP response for listing an account's server registrations.
type ServerAccountsResponse struct {
	Code     int32               `json:"code"`
	Accounts []ServerAccountItem `json:"accounts"`
}

// CreateOrderRequest is the HTTP payload for creating a channel payment order.
type CreateOrderRequest struct {
	UID       uint64            `json:"uid"`
	ServerID  string            `json:"server_id"`
	ProductID string            `json:"product_id"`
	Amount    int64             `json:"amount"`
	Channel   string            `json:"channel"`
	Extra     map[string]string `json:"extra"`
}

// CreateOrderResponse is the HTTP response for order creation.
type CreateOrderResponse struct {
	Code           int32             `json:"code"`
	OrderID        string            `json:"order_id,omitempty"`
	Channel        string            `json:"channel,omitempty"`
	ChannelOrderID string            `json:"channel_order_id,omitempty"`
	PayParams      map[string]string `json:"pay_params,omitempty"`
}

// QueryOrderResponse is the HTTP response for querying order details.
type QueryOrderResponse struct {
	Code           int32             `json:"code"`
	OrderID        string            `json:"order_id,omitempty"`
	Channel        string            `json:"channel,omitempty"`
	ChannelOrderID string            `json:"channel_order_id,omitempty"`
	UID            uint64            `json:"uid,omitempty"`
	ProductID      string            `json:"product_id,omitempty"`
	Amount         int64             `json:"amount,omitempty"`
	ServerID       string            `json:"server_id,omitempty"`
	Status         int32             `json:"status,omitempty"`
	PayParams      map[string]string `json:"pay_params,omitempty"`
}

// UpsertChannelRequest is the admin HTTP payload for creating or editing a distribution channel.
type UpsertChannelRequest struct {
	Code       string         `json:"code"`
	Name       string         `json:"name"`
	Platform   string         `json:"platform"`
	Enabled    bool           `json:"enabled"`
	Version    string         `json:"version"`
	MinVersion string         `json:"minVersion"`
	CDNURL     string         `json:"cdnUrl"`
	UpdateURL  string         `json:"updateUrl"`
	ReviewMode bool           `json:"reviewMode"`
	Extras     []ChannelExtra `json:"extras"`
	Reason     string         `json:"reason"`
}

// UpdateLoginMethodRequest is the admin HTTP payload for toggling a project login method.
type UpdateLoginMethodRequest struct {
	On bool `json:"on"`

	Reason string `json:"reason"`
}

// UpdateRuleRequest is the admin HTTP payload for changing the project default access rule.
type UpdateRuleRequest struct {
	Rule   int    `json:"rule"`
	Reason string `json:"reason"`
}

// AdminCreateAccountRequest is the admin HTTP payload for creating a platform account.
type AdminCreateAccountRequest struct {
	ChannelCode string `json:"channelCode"`
	Account     string `json:"account"`
	Nickname    string `json:"nickname"`
	Password    string `json:"password"`
	SID         uint32 `json:"sid"`
	Channel     int    `json:"channel"`
	White       bool   `json:"white"`
	Reason      string `json:"reason"`
}

// BulkAccountsRequest is the admin HTTP payload for batch account actions.
type BulkAccountsRequest struct {
	UIDs   []uint64  `json:"uids"`
	Action Operation `json:"action"`
	Reason string    `json:"reason"`
}
