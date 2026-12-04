/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  gamepay
 * @Version: 1.0.0
 * @Date: 2026/12/04 10:31
 * @Update liwei 2026/12/4 10:31
 */

package biz

import (
	"context"
	v1 "gamepay-service/api/gamepay/v1"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/google/wire"
)

// ProviderSet 是 biz 包的 providers。
var ProviderSet = wire.NewSet(NewGamePayUsecase)

const (
	PayStatusUnpaid         = 1
	PayGameStatusUnnotified = 1
)

// PayOrder 游戏支付订单
type PayOrder struct {
	PayOrderNumber string
	UserId         int64
	PayAmount      float64
	PayStatus      int32
}

type PayOrderPage struct {
	Orders   []*PayOrder
	Total    int64
	Page     int32
	PageSize int32
}
type GamePayGame struct {
	GameID             int64
	AppID              string
	UserID             int64
	ServerID           string
	GamePlayID         string
	PropsName          string
	PropsID            string
	PayAmount          float64
	PayCurrency        string
	PayWay             int8
	PayIP              string
	Extend             string
	SdkVersion         string
	IsSandbox          int8
	PaySway            string
	PromoCode          string
	GamePlayerName     string
	PhoneModel         string
	PhoneSystemVersion string
	ReceiptMD5         string
}

// GamePayUsecase 游戏支付用例接口
type GamePayRepo interface {
	GetOrder(context.Context, int64, string) (*PayOrder, error)
	ListOrdersWithPage(context.Context, int64, int32, int32) (*PayOrderPage, error)
	CreateOrder(context.Context, *v1.CreateOrderRequest) (*PayOrder, error)
}

type GamePayUsecase struct {
	repo GamePayRepo
}

// NewGamePayUsecase 创建一个新的 GamePayUsecase 实例
func NewGamePayUsecase(repo GamePayRepo) *GamePayUsecase {
	return &GamePayUsecase{repo: repo}
}

// GetOrder 获取游戏支付订单
func (uc *GamePayUsecase) GetOrder(ctx context.Context, gameID int64, orderNo string) (*PayOrder, error) {
	if gameID <= 0 {
		return nil, errors.BadRequest("INVALID_GAME_ID", "invalid game id")
	}
	if strings.TrimSpace(orderNo) == "" {
		return nil, errors.BadRequest("INVALID_ORDER_NO", "invalid order no")
	}
	return uc.repo.GetOrder(ctx, gameID, orderNo)
}

// ListOrdersWithPage 分页查询游戏支付订单
func (uc *GamePayUsecase) ListOrdersWithPage(ctx context.Context, gameID int64, page int32, pageSize int32) (*PayOrderPage, error) {
	if gameID <= 0 {
		return nil, errors.BadRequest("INVALID_GAME_ID", "invalid game id")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.ListOrdersWithPage(ctx, gameID, page, pageSize)
}

func (uc *GamePayUsecase) CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*PayOrder, error) {
	if req.GameId <= 0 {
		return nil, errors.BadRequest("INVALID_GAME_ID", "invalid game id")
	}
	if req.UserId <= 0 {
		return nil, errors.BadRequest("INVALID_USER_ID", "invalid user id")
	}
	if req.PayAmount <= 0 {
		return nil, errors.BadRequest("INVALID_PAY_AMOUNT", "invalid pay amount")
	}
	if strings.TrimSpace(req.PayCurrency) == "" {
		return nil, errors.BadRequest("INVALID_PAY_CURRENCY", "invalid pay currency")
	}
	if len(strings.TrimSpace(req.PaySway)) == 0 {
		return nil, errors.BadRequest("INVALID_PAY_SWAY", "invalid pay sway")
	}

	return uc.repo.CreateOrder(ctx, req)
}
