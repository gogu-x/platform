package internal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogu-x/platform/channel"
	"github.com/gogu-x/platform/store"
)

func (p *ProjectActor) registerOrderRoutes() {
	p.register(&CreateOrderReq{}, p.onCreateOrder)
	p.register(&QueryOrderReq{}, p.onQueryOrder)
	p.register(&DeliverOrderReq{}, p.onDeliverOrder)
}

func (p *ProjectActor) onCreateOrder(msg interface{}) (interface{}, error) {
	req := msg.(*CreateOrderReq)
	chCode := store.CanonicalChannelCode(req.ChannelCode)
	openID := ""
	if acc, err := p.repo.GetAccountByUID(req.UID); err == nil {
		if chCode == "" && acc.ChannelCode != "" {
			chCode = acc.ChannelCode
		}
		openID = acc.OpenID
	}
	provider, err := channel.DefaultRegistry().Resolve(chCode)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidParam, err)
	}
	chCfg, _ := p.repo.GetChannel(provider.Code())
	orderID := fmt.Sprintf("%s-%s-%d-%d", p.projectID, provider.Code(), req.UID, time.Now().UnixNano())
	payResp, err := provider.CreatePayment(context.Background(), chCfg, channel.PaymentCreateReq{
		ProjectID: p.projectID, OrderID: orderID, UID: req.UID,
		ServerID: req.ServerID, ProductID: req.ProductID, Amount: req.Amount,
		OpenID: openID, Extra: req.Extra,
	})
	if err != nil {
		return nil, err
	}
	order := store.Order{
		OrderID: orderID, ChannelCode: provider.Code(), ChannelOrderID: payResp.ChannelOrderID,
		UID: req.UID, ProductID: req.ProductID, Amount: req.Amount, ServerID: req.ServerID,
		Status: store.OrderStatusPending, PayParams: payResp.PayParams,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := p.repo.SaveOrder(order); err != nil {
		return nil, err
	}
	return &CreateOrderResp{
		OrderID: orderID, ChannelCode: provider.Code(),
		ChannelOrderID: payResp.ChannelOrderID, PayParams: payResp.PayParams,
	}, nil
}

func (p *ProjectActor) onQueryOrder(msg interface{}) (interface{}, error) {
	req := msg.(*QueryOrderReq)
	return p.repo.QueryOrder(req.OrderID)
}

func (p *ProjectActor) onDeliverOrder(msg interface{}) (interface{}, error) {
	req := msg.(*DeliverOrderReq)
	chCode := store.CanonicalChannelCode(req.ChannelCode)
	if chCode == "" && req.OrderID != "" {
		if existing, err := p.repo.QueryOrder(req.OrderID); err == nil && existing.ChannelCode != "" {
			chCode = existing.ChannelCode
		}
	}
	provider, err := channel.DefaultRegistry().Resolve(chCode)
	if err != nil {
		return store.ErrCodeParam, nil
	}
	chCfg, _ := p.repo.GetChannel(provider.Code())
	res, err := provider.VerifyPaymentWebhook(context.Background(), chCfg, channel.PaymentWebhookReq{
		OrderID: req.OrderID, Signature: req.Signature, Timestamp: req.Timestamp,
		Body: req.Body, Query: req.Query, Headers: req.Headers,
	})
	if err != nil {
		if errors.Is(err, channel.ErrInvalidSignature) {
			return store.ErrCodeUnauthorized, nil
		}
		return store.ErrCodeParam, nil
	}
	if !res.Paid {
		return store.ErrCodeOK, nil
	}
	return p.repo.DeliverOrder(res.OrderID, res.ChannelOrderID), nil
}
