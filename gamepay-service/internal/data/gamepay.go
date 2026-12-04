/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  gamepay
 * @Version: 1.0.0
 * @Date: 2026/12/04 10:39
 * @Update liwei 2026/12/4 10:39
 */

package data

import (
	"context"
	stderrors "errors"
	v1 "gamepay-service/api/gamepay/v1"
	"gamepay-service/internal/biz"
	"gamepay-service/internal/pkg/idgen"
	"strconv"
	"time"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
)

type gamePayRepo struct {
	data *Data
	log  *log.Helper
	ids  *idgen.Generator
}

type GamePayGame struct {
	ID                  uint           `gorm:"primaryKey;autoIncrement;column:id"`
	CreatedAt           *time.Time     `gorm:"column:created_at"`
	UpdatedAt           *time.Time     `gorm:"column:updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"column:deleted_at;index"` // 软删除
	GameID              int            `gorm:"column:game_id;default:0;not null;comment:'游戏id'"`
	AppID               string         `gorm:"column:app_id;size:16;default:'';not null;comment:'游戏appid'"`
	UserID              int64          `gorm:"column:user_id;default:0;not null;comment:'用户id'"`
	ServerID            string         `gorm:"column:server_id;size:16;default:'';not null;comment:'区服id'"`
	GamePlayID          string         `gorm:"column:game_play_id;size:32;default:'';not null;comment:'玩家游戏内id'"`
	OrderNumber         string         `gorm:"column:order_number;size:100;default:'';not null"`
	PayOrderNumber      string         `gorm:"column:pay_order_number;size:100;default:'';not null;uniqueIndex:uix_tab_user_pay_game_1_pay_order_number;comment:'服务器生成订单号'"`
	PropsName           *string        `gorm:"column:props_name;size:255;comment:'商品名称'"`
	PropsID             *string        `gorm:"column:props_id;size:100;comment:'商品id'"`
	PayAmount           float64        `gorm:"column:pay_amount;type:decimal(10,2);default:0.00;not null;comment:'支付金额(最小单位元)'"`
	PayCurrency         string         `gorm:"column:pay_currency;size:50;default:'';not null;comment:'货币单位'"`
	PayRealAmount       float64        `gorm:"column:pay_real_amount;type:decimal(10,2);default:0.00;not null;comment:'实际支付金额(最小单位元)'"`
	PayRealCurrency     string         `gorm:"column:pay_real_currency;size:50;default:'';not null;comment:'实际支付单位'"`
	PayTime             int64          `gorm:"column:pay_time;default:0;not null"`
	PayStatus           int8           `gorm:"column:pay_status;default:0;not null;comment:'支付状态 1未支付 2支付失败 3未验证 4验证失败 5支付成功'"`
	PayGameStatus       int8           `gorm:"column:pay_game_status;default:0;not null;comment:'游戏支付通知状态 1未通知 2通知失败 3通知游戏返回结果失败 4通知成功'"`
	PayWay              int8           `gorm:"column:pay_way;default:0;not null;comment:'支付方式(1:支付宝,2:微信(扫码)3微信app 4 威富通 5聚宝云 6竣付通7苹果支付 8谷歌支付'"`
	PayIP               string         `gorm:"column:pay_ip;size:255;default:'';not null;comment:'支付IP'"`
	Extend              *string        `gorm:"column:extend;size:100;default:'';comment:'通知游戏方扩展(一般是游戏方透传)用于返回给游戏方'"`
	ExtendMd5           string         `gorm:"column:extend_md5;size:32;not null;comment:'通知游戏方扩展md5'"`
	SdkVersion          string         `gorm:"column:sdk_version;size:255;default:'';not null;comment:'sdk版本'"`
	ApplyStatus         int8           `gorm:"column:apply_status;default:0;not null;comment:'申请补发状态 0未触发 1申请补发 2审核补发(补发处理)'"`
	ApplyContent        *string        `gorm:"column:apply_content;size:100;default:'';comment:'申请补发备注'"`
	IsSandbox           int8           `gorm:"column:is_sandbox;default:0;not null;comment:'标记是否为沙盒 0为正式服 1为沙盒'"`
	ReceiptMd5          string         `gorm:"column:receipt_md5;size:32;default:'';not null;comment:'客服端上传的第三方参数md5'"`
	ReceiptVeryfyStatus int8           `gorm:"column:receipt_veryfy_status;default:0;not null;comment:'参数验证状态0未验证1以验证'"`
	PhoneModel          *string        `gorm:"column:phone_model;size:100;comment:'型号'"`
	PhoneSystemVersion  *string        `gorm:"column:phone_system_version;size:100;comment:'系统版本'"`
	GamePlayerName      string         `gorm:"column:game_player_name;size:32;default:'';not null;comment:'玩家名称'"`
	PromoCode           string         `gorm:"column:promo_code;size:100;default:'';not null;comment:'活動代碼'"`
	PaySway             string         `gorm:"column:pay_sway;size:100;default:'';not null;comment:'二级支付类型'"`
}

func (tab *GamePayGame) TableName(gameId int64) string {
	return "tab_user_pay_game_" + strconv.FormatInt(gameId, 10)
}

func NewGamePayRepo(data *Data, logger log.Logger, ids *idgen.Generator) biz.GamePayRepo {
	return &gamePayRepo{
		data: data,
		log:  log.NewHelper(logger),
		ids:  ids,
	}
}

func (r *gamePayRepo) GetOrder(ctx context.Context, gameID int64, orderNo string) (*biz.PayOrder, error) {
	if gameID <= 0 {
		return nil, kerrors.BadRequest(
			"GAME_ID_INVALID", "game_id must be positive",
		)
	}

	table := "tab_user_pay_game_" + strconv.FormatInt(gameID, 10)

	var row biz.PayOrder
	err := r.data.db.WithContext(ctx).
		Table(table).
		Select("pay_order_number", "user_id", "pay_amount", "pay_status").
		Where("pay_order_number = ?", orderNo).Where("deleted_at IS NULL").Limit(1).
		Take(&row).Error

	if stderrors.Is(err, gorm.ErrRecordNotFound) {
		return nil, kerrors.NotFound(
			"ORDER_NOT_FOUND", "order not found",
		)
	}
	if err != nil {
		r.log.Errorf("query payment order game_id=%d: %v", gameID, err)
		return nil, kerrors.InternalServer(
			"ORDER_QUERY_FAILED", "query order failed",
		)
	}

	return &row, nil
}

// ListOrdersWithPage 分页查询游戏支付订单
func (r *gamePayRepo) ListOrdersWithPage(ctx context.Context, gameID int64, page int32, pageSize int32) (*biz.PayOrderPage, error) {
	if gameID <= 0 {
		return nil, kerrors.BadRequest(
			"GAME_ID_INVALID", "game_id must be positive",
		)
	}

	table := "tab_user_pay_game_" + strconv.FormatInt(gameID, 10)
	var orders []*biz.PayOrder
	var total int64
	err := r.data.db.WithContext(ctx).
		Table(table).
		Select("pay_order_number", "user_id", "pay_amount", "pay_status").
		Where("deleted_at IS NULL").
		Count(&total).
		Order("created_at DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&orders).Error

	if err != nil {
		r.log.Errorf("list payment orders game_id=%d: %v", gameID, err)
		return nil, kerrors.InternalServer(
			"ORDER_LIST_FAILED", "list orders failed",
		)
	}
	return &biz.PayOrderPage{
		Orders:   orders,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (r *gamePayRepo) CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*biz.PayOrder, error) {
	if req == nil || req.GetGameId() <= 0 {
		return nil, kerrors.BadRequest("GAME_ID_INVALID", "game_id must be positive")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	snowflake, err := r.ids.Next()
	if err != nil {
		return nil, kerrors.ServiceUnavailable("ORDER_ID_UNAVAILABLE", "cannot allocate order number; retry later")
	}
	table := "tab_user_pay_game_" + strconv.FormatInt(req.GameId, 10)
	orderNumber := strconv.FormatInt(snowflake, 10) + "_" + strconv.FormatInt(req.GameId, 10)
	model := &GamePayGame{
		GameID:             int(req.GameId),
		PayOrderNumber:     orderNumber,
		PayStatus:          biz.PayStatusUnpaid,
		PayGameStatus:      biz.PayGameStatusUnnotified,
		AppID:              req.AppId,
		UserID:             req.UserId,
		ServerID:           req.ServerId,
		GamePlayID:         req.GamePlayId,
		PropsName:          &req.PropsName,
		PropsID:            &req.PropsId,
		PayAmount:          req.PayAmount,
		PayCurrency:        req.PayCurrency,
		PaySway:            req.PaySway,
		PayIP:              req.PayIp,
		Extend:             &req.Extend,
		SdkVersion:         req.SdkVersion,
		PromoCode:          req.PromoCode,
		GamePlayerName:     req.GamePlayerName,
		PhoneModel:         &req.PhoneModel,
		PhoneSystemVersion: &req.PhoneSystemVersion,
		ReceiptMd5:         req.GetReceiptMd5(),
	}
	err = r.data.db.WithContext(ctx).Table(table).Create(model).Error
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		r.log.Errorf("create payment order game_id=%d: %v", req.GameId, err)
		return nil, kerrors.InternalServer("ORDER_CREATE_FAILED", "create order failed")
	}
	return &biz.PayOrder{
		PayOrderNumber: model.PayOrderNumber,
		UserId:         model.UserID,
		PayAmount:      model.PayAmount,
		PayStatus:      int32(model.PayStatus),
	}, nil
}
