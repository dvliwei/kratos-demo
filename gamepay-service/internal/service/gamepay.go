/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  gamepay
 * @Version: 1.0.0
 * @Date: 2026/12/04 10:59
 * @Update liwei 2026/12/4 10:59
 */

package service

import (
	"context"
	v1 "gamepay-service/api/gamepay/v1"
	"gamepay-service/internal/biz"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewGamePayService)

type GamePayService struct {
	uc *biz.GamePayUsecase
	v1.UnimplementedGamePayServer
}

func NewGamePayService(uc *biz.GamePayUsecase) *GamePayService {
	return &GamePayService{uc: uc}
}

func (s *GamePayService) GetOrder(ctx context.Context, req *v1.GetOrderRequest) (*v1.GetOrderReply, error) {
	order, err := s.uc.GetOrder(ctx, req.GameId, req.OrderNo)
	if err != nil {
		return nil, err
	}

	return &v1.GetOrderReply{
		OrderNo:   order.PayOrderNumber,
		UserId:    order.UserId,
		PayAmount: order.PayAmount,
		Status:    order.PayStatus,
	}, nil
}

func (s *GamePayService) ListOrdersWithPage(ctx context.Context, req *v1.ListOrdersRequest) (*v1.ListOrdersReply, error) {
	page := req.Page
	pageSize := req.PageSize

	orderPage, err := s.uc.ListOrdersWithPage(ctx, req.GameId, page, pageSize)
	if err != nil {
		return nil, err
	}

	orders := make([]*v1.GetOrderReply, len(orderPage.Orders))
	for i, order := range orderPage.Orders {
		orders[i] = &v1.GetOrderReply{
			OrderNo:   order.PayOrderNumber,
			UserId:    order.UserId,
			PayAmount: order.PayAmount,
			Status:    order.PayStatus,
		}
	}

	return &v1.ListOrdersReply{
		Orders:   orders,
		Total:    orderPage.Total,
		Page:     orderPage.Page,
		PageSize: orderPage.PageSize,
	}, nil
}

func (s *GamePayService) CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*v1.CreateOrderReply, error) {
	order, err := s.uc.CreateOrder(ctx, req)
	if err != nil {
		return nil, err
	}

	return &v1.CreateOrderReply{
		OrderNo:   order.PayOrderNumber,
		GameId:    req.GetGameId(),
		PayAmount: order.PayAmount,
		Status:    order.PayStatus,
	}, nil
}
