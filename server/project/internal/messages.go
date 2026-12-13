package internal

import "github.com/gogu-x/platform/store"

type ResolveProjectReq struct {
	ProjectID   string
	DefaultName string
}
type GetSnapshotReq struct{}
type GetMetaReq struct{}
type UpdateAuthReq struct {
	SignAlgo               string
	TokenTTL               int
	RequirePlatformAccount bool
	LoginEndpoint          string
	VerifyEndpoint         string
	CallbackURL            string
	IPWhitelist            []string
	Reason                 string
}
type RotateSecretReq struct {
	Reason string
}
type UpsertChannelReq struct {
	Channel    store.ChannelConfig
	CreateOnly bool
	Reason     string
}
type GetChannelReq struct {
	Code string
}
type UpdateLoginMethodReq struct {
	Index int
	On    bool

	Reason string
}
type UpdateRuleReq struct {
	Rule   int
	Reason string
}
type CreateAccountReq struct {
	Code        string
	ClientInfo  *store.ClientInfo `json:"client_info,omitempty" bson:"client_info,omitempty"`
	ChannelCode string
	Account     string
	OpenID      string
	Nickname    string
	Password    string
	ServerID    uint32
	Channel     int
	White       bool
	Reason      string
}
type CreateAccountResp struct {
	Code    store.ErrCode
	Account *store.Account
	Token   string
}
type LoginReq struct {
	ClientInfo  *store.ClientInfo `json:"client_info,omitempty" bson:"client_info,omitempty"`
	ChannelCode string
	Account     string
	Password    string
	Code        string
	OpenID      string
	Nickname    string
	ServerID    uint32
	Extra       map[string]string
}
type LoginResp struct {
	Code        store.ErrCode
	UID         uint64
	Token       string
	ServerID    uint32
	ChannelCode string
	OpenID      string
	Reason      string
}
type VerifyTokenReq struct {
	Token string
}
type VerifyTokenResp struct {
	Valid bool
	UID   uint64
	Code  store.ErrCode
}
type GetServerAccountsReq struct {
	Code        string
	ChannelCode string
	Account     string
}
type BulkAccountsReq struct {
	UIDs   []uint64
	Action store.Operation
	Reason string
}
type SimulateLoginReq struct {
	UID uint64
}
type CreateOrderReq struct {
	UID         uint64
	ServerID    string
	ProductID   string
	Amount      int64
	ChannelCode string
	Extra       map[string]string
}
type CreateOrderResp struct {
	OrderID        string
	ChannelCode    string
	ChannelOrderID string
	PayParams      map[string]string
}
type QueryOrderReq struct {
	OrderID string
}
type DeliverOrderReq struct {
	ChannelCode string
	OrderID     string
	Signature   string
	Timestamp   string
	Body        []byte
	Query       map[string]string
	Headers     map[string]string
}
