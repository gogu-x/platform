package store

// ErrCode defines platform HTTP/JSON business error codes (pure Go, no protobuf dependency).
type ErrCode int32

const (
	ErrCodeOK              ErrCode = 0
	ErrCodeUnknown         ErrCode = -1
	ErrCodeParam           ErrCode = -2
	ErrCodeUnauthorized    ErrCode = -1001
	ErrCodeLoginInProgress ErrCode = -1002
	ErrCodeServerNotFound  ErrCode = -1003
	ErrCodeUsernameExists  ErrCode = -2001
	ErrCodeWrongPassword   ErrCode = -2002
	ErrCodeInternal        ErrCode = -2003
	ErrCodeAccountNotFound ErrCode = -2004
	ErrCodeInvalidToken    ErrCode = -2005
	ErrCodeNotFound        ErrCode = -2006
	ErrCodeConflict        ErrCode = -2007
	ErrCodeOrderNotFound   ErrCode = -7001
)

// OrderStatus defines order lifecycle states (pure Go, no protobuf dependency).
type OrderStatus int32

const (
	OrderStatusPending   OrderStatus = 0
	OrderStatusPaid      OrderStatus = 1
	OrderStatusDelivered OrderStatus = 2
)
