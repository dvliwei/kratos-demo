/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  gamepay
 * @Version: 1.0.0
 * @Date: 2026/12/04 11:23
 * @Update liwei 2026/12/4 11:23
 */

package biz

import (
	"context"
	v1 "gamepay-service/api/gamepay/v1"
	"gateway-service/internal/pkg/clientip"
)

type PayOrder struct {
	OrderNo   string
	UserID    int64
	PayAmount float64
	Status    int32
}
type PayOrderPage struct {
	Total    int64
	Orders   []*PayOrder
	Page     int32
	PageSize int32
}
type GamePayRepo interface {
	GetOrder(context.Context, int64, string) (*PayOrder, error)
	ListOrdersWithPage(ctx context.Context, gameID int64, page, pageSize int32) (*PayOrderPage, error)
	CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*v1.CreateOrderReply, error)
}

type GamePayUseCase struct {
	repo GamePayRepo
}

func NewGamePayUseCase(repo GamePayRepo) *GamePayUseCase {
	return &GamePayUseCase{repo: repo}
}

func (uc *GamePayUseCase) GetOrder(
	ctx context.Context,
	gameID int64,
	orderNo string,
) (*PayOrder, error) {
	return uc.repo.GetOrder(ctx, gameID, orderNo)
}

func (uc *GamePayUseCase) ListOrdersWithPage(
	ctx context.Context,
	gameID int64,
	page int32,
	pageSize int32,
) (*PayOrderPage, error) {
	return uc.repo.ListOrdersWithPage(
		ctx,
		gameID,
		page,
		pageSize,
	)
}

func (uc *GamePayUseCase) CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*v1.CreateOrderReply, error) {
	req.PayIp = clientip.FromContext(ctx)
	return uc.repo.CreateOrder(ctx, req)
}
