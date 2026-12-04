package data

import (
	"context"
	"time"

	gamepayv1 "gamepay-service/api/gamepay/v1"
	"gateway-service/internal/biz"
	"gateway-service/internal/conf"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
)

type gamePayRepo struct {
	client gamepayv1.GamePayClient
}

func NewGamePayRepo(
	clients *conf.Clients,
) (biz.GamePayRepo, func(), error) {
	endpoint := "127.0.0.1:9600"

	if configured := clients.GetGamePay().GetEndpoint(); configured != "" {
		endpoint = configured
	}

	conn, err := kgrpc.DialInsecure(
		context.Background(),
		kgrpc.WithEndpoint(endpoint),
		kgrpc.WithTimeout(2*time.Second),
		kgrpc.WithMiddleware(
			recovery.Recovery(),
			tracing.Client(),
		),
	)
	if err != nil {
		return nil, nil, err
	}

	repo := &gamePayRepo{
		client: gamepayv1.NewGamePayClient(conn),
	}

	cleanup := func() {
		_ = conn.Close()
	}

	return repo, cleanup, nil
}

func (r *gamePayRepo) GetOrder(
	ctx context.Context,
	gameID int64,
	orderNo string,
) (*biz.PayOrder, error) {
	resp, err := r.client.GetOrder(
		withRequestID(ctx),
		&gamepayv1.GetOrderRequest{
			GameId:  gameID,
			OrderNo: orderNo,
		},
	)
	if err != nil {
		return nil, err
	}

	return &biz.PayOrder{
		OrderNo:   resp.GetOrderNo(),
		UserID:    resp.GetUserId(),
		PayAmount: resp.GetPayAmount(),
		Status:    resp.GetStatus(),
	}, nil
}

func (r *gamePayRepo) ListOrdersWithPage(
	ctx context.Context,
	gameID int64,
	page int32,
	pageSize int32,
) (*biz.PayOrderPage, error) {
	resp, err := r.client.ListOrdersWithPage(
		withRequestID(ctx),
		&gamepayv1.ListOrdersRequest{
			GameId:   gameID,
			Page:     page,
			PageSize: pageSize,
		},
	)
	if err != nil {
		return nil, err
	}

	orders := make([]*biz.PayOrder, 0, len(resp.GetOrders()))

	for _, order := range resp.GetOrders() {
		orders = append(orders, &biz.PayOrder{
			OrderNo:   order.GetOrderNo(),
			UserID:    order.GetUserId(),
			PayAmount: order.GetPayAmount(),
			Status:    order.GetStatus(),
		})
	}

	return &biz.PayOrderPage{
		Orders:   orders,
		Total:    resp.GetTotal(),
		Page:     resp.GetPage(),
		PageSize: resp.GetPageSize(),
	}, nil
}

func (r *gamePayRepo) CreateOrder(ctx context.Context, req *gamepayv1.CreateOrderRequest) (*gamepayv1.CreateOrderReply, error) {
	return r.client.CreateOrder(withRequestID(ctx), req)
}
