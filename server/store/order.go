package store

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Order struct {
	ID             bson.ObjectID     `bson:"_id,omitempty"              json:"_id,omitempty"`
	OrderID        string            `bson:"order_id"                   json:"order_id"`
	ChannelCode    string            `bson:"channel_code,omitempty"     json:"channel"`
	ChannelOrderID string            `bson:"channel_order_id,omitempty" json:"channel_order_id,omitempty"`
	UID            uint64            `bson:"uid"                        json:"uid"`
	ProductID      string            `bson:"product_id"                 json:"product_id"`
	Amount         int64             `bson:"amount,omitempty"           json:"amount,omitempty"`
	ServerID       string            `bson:"server_id"                  json:"server_id"`
	Status         OrderStatus       `bson:"status"                     json:"status"`
	PayParams      map[string]string `bson:"pay_params,omitempty"       json:"pay_params,omitempty"`
	CreatedAt      time.Time         `bson:"created_at"                 json:"created_at"`
	UpdatedAt      time.Time         `bson:"updated_at"                 json:"updated_at"`
}
