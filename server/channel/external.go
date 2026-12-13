package channel

import "github.com/gogu-x/platform/channel/internal"

var (
	ErrUnsupportedChannel = internal.ErrUnsupportedChannel
	ErrInvalidCredential  = internal.ErrInvalidCredential
	ErrInvalidSignature   = internal.ErrInvalidSignature
)

type (
	Provider             = internal.Provider
	Registry             = internal.Registry
	LoginPayload         = internal.LoginPayload
	AuthIdentity         = internal.AuthIdentity
	PaymentCreateReq     = internal.PaymentCreateReq
	PaymentCreateResp    = internal.PaymentCreateResp
	PaymentWebhookReq    = internal.PaymentWebhookReq
	PaymentWebhookResult = internal.PaymentWebhookResult
)

func DefaultRegistry() *Registry { return internal.DefaultRegistry() }
func NewRegistry() *Registry     { return internal.NewRegistry() }
