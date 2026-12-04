/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  gateway
 * @Version: 1.0.0
 * @Date: 2026/05/29 20:18
 * @Update liwei 2026/5/29 20:18
 */

package service

import (
	"context"
	gamepayv1 "gamepay-service/api/gamepay/v1"
	v1 "gateway-service/api/gateway/v1"
	"gateway-service/internal/biz"
	"strconv"

	"google.golang.org/protobuf/reflect/protoreflect"
)

type GatewayService struct {
	// 实现 GatewayServiceServer 接口
	v1.UnimplementedGatewayServiceServer
	uc         *biz.UserUseCase
	gameAppUC  *biz.GameAppUseCase
	deviceUC   *biz.DeviceUseCase
	gameUserUC *biz.GameUserUseCase
	gamePayUC  *biz.GamePayUseCase
}

func NewGatewayService(uc *biz.UserUseCase, gameAppUC *biz.GameAppUseCase, deviceUC *biz.DeviceUseCase, gameUserUC *biz.GameUserUseCase, gamePayUC *biz.GamePayUseCase) *GatewayService {
	return &GatewayService{
		uc:         uc,
		gameAppUC:  gameAppUC,
		deviceUC:   deviceUC,
		gameUserUC: gameUserUC,
		gamePayUC:  gamePayUC,
	}
}

func (a *GatewayService) LoginGameUser(ctx context.Context, req *v1.GameUserLoginRequest) (*v1.GameUserLoginReply, error) {
	result, err := a.gameUserUC.Login(ctx, req.GetAccount(), req.GetPassword(), req.UserId)
	if err != nil {
		return nil, err
	}
	return &v1.GameUserLoginReply{UserId: result.UserID, Account: result.Account, NickName: result.NickName, Token: result.Token, ExpiresAt: result.ExpiresAt}, nil
}

func (a *GatewayService) GetGatewayInfo(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserReply, error) {
	reply, err := a.uc.GetUser(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &v1.GetUserReply{
		Id:    reply.ID,
		Name:  reply.Name,
		Email: reply.Email,
	}, nil
}

func (a *GatewayService) ListUsersWithPage(ctx context.Context, req *v1.ListUsersRequest) (*v1.ListUsersReply, error) {
	var search *biz.SearchUser
	if req.GetSearch() != nil {
		search = &biz.SearchUser{
			Name:  req.GetSearch().GetName(),
			Email: req.GetSearch().GetEmail(),
		}
	}

	users, total, err := a.uc.ListUsersWithPage(ctx, int(req.GetPage()), int(req.GetPageSize()), search)
	if err != nil {
		return nil, err
	}

	replyUsers := make([]*v1.SearchUser, 0, len(users))
	for _, user := range users {
		replyUsers = append(replyUsers, &v1.SearchUser{
			Id:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		})
	}

	return &v1.ListUsersReply{
		Total: int32(total),
		Users: replyUsers,
	}, nil
}

func (a *GatewayService) GetGameApp(ctx context.Context, req *v1.GetGameAppRequest) (*v1.GetGameAppReply, error) {
	gameApp, err := a.gameAppUC.GetGameApp(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &v1.GetGameAppReply{
		GameApp: &v1.GameAppInfo{
			Id:     int64(gameApp.ID),
			Name:   gameApp.Name,
			GameId: strconv.FormatInt(gameApp.GameID, 10),
			AppKey: gameApp.AppKey,
		},
	}, nil
}

func (a *GatewayService) GetUserGameAppStats(ctx context.Context, req *v1.GetUserGameAppStatsRequest) (*v1.GetUserGameAppStatsReply, error) {
	result := &v1.GetUserGameAppStatsReply{}
	totalUsers, err := a.uc.GetUserCount(ctx)
	if err == nil {
		result.TotalUsers = int64(totalUsers)
	}
	totalGameApps, err := a.gameAppUC.CountGameApps(ctx)
	if err == nil {
		result.TotalGameApps = int64(totalGameApps)
	}
	return result, nil
}

// Login 用户邮箱密码登录
func (a *GatewayService) Login(ctx context.Context, req *v1.LoginRequest) (*v1.LoginReply, error) {
	name, token, err := a.uc.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	return &v1.LoginReply{
		Name:  *name,
		Token: *token,
	}, nil
}

func (u *GatewayService) ListGameAppsWithPage(ctx context.Context, req *v1.ListGameAppsRequest) (*v1.ListGameAppsReply, error) {
	infos, total, err := u.gameAppUC.ListGameAppsWithPage(ctx, int(req.GetPage()), int(req.GetPageSize()), &biz.GameAppsSearch{
		Name:   req.GetSearch().GetName(),
		TypeOs: gameAppsSearchTypeOS(req.GetSearch()),
	})
	if err != nil {
		return nil, err
	}
	gameAppInfos := make([]*v1.GameAppInfoV2, 0, len(infos))
	for _, info := range infos {
		gameAppInfos = append(gameAppInfos, &v1.GameAppInfoV2{
			Id:     info.Id,
			AppId:  info.AppId,
			GameId: info.GameId,
			Name:   info.Name,
			AppKey: info.AppKey,
		})
	}
	return &v1.ListGameAppsReply{
		Total: uint64(total),
		Infos: gameAppInfos,
	}, nil
}

func gameAppsSearchTypeOS(search *v1.GameAppsSearch) *int32 {
	if search == nil {
		return nil
	}
	field := search.ProtoReflect().Descriptor().Fields().ByName(protoreflect.Name("type_os"))
	if field == nil || !search.ProtoReflect().Has(field) {
		return nil
	}
	typeOS := search.GetTypeOs()
	return &typeOS
}

func (a *GatewayService) UpdateUserName(ctx context.Context, req *v1.UpdateUserNameRequest) (*v1.UpdateUserNameReply, error) {
	id, name, err := a.uc.UpdateUserName(ctx, req.GetId(), req.GetName())
	if err != nil {
		return nil, err
	}
	return &v1.UpdateUserNameReply{
		Id:   int64(id),
		Name: name,
	}, nil
}

func (a *GatewayService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.CreateUserReply, error) {
	id, err := a.uc.CreateUser(ctx, req.GetName(), req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	return &v1.CreateUserReply{
		Id: int64(id),
	}, nil
}

func (a *GatewayService) GetUserDeviceInfo(ctx context.Context, req *v1.GetUserDeviceRequest) (*v1.GetUserDeviceReply, error) {
	device, err := a.deviceUC.GetDevice(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &v1.GetUserDeviceReply{
		DeviceId:   strconv.FormatUint(device.ID, 10),
		DeviceName: device.Name,
	}, nil
}

func (a *GatewayService) GetGamePayOrder(
	ctx context.Context,
	req *v1.GetGamePayOrderRequest,
) (*v1.GetGamePayOrderReply, error) {
	order, err := a.gamePayUC.GetOrder(
		ctx,
		req.GetGameId(),
		req.GetOrderNo(),
	)
	if err != nil {
		return nil, err
	}

	return &v1.GetGamePayOrderReply{
		OrderNo:   order.OrderNo,
		UserId:    order.UserID,
		PayAmount: order.PayAmount,
		Status:    order.Status,
	}, nil
}

func (a *GatewayService) ListGamePayOrdersWithPage(
	ctx context.Context,
	req *gamepayv1.ListOrdersRequest,
) (*gamepayv1.ListOrdersReply, error) {
	result, err := a.gamePayUC.ListOrdersWithPage(
		ctx,
		req.GetGameId(),
		req.GetPage(),
		req.GetPageSize(),
	)
	if err != nil {
		return nil, err
	}

	orders := make(
		[]*gamepayv1.GetOrderReply,
		0,
		len(result.Orders),
	)

	for _, order := range result.Orders {
		orders = append(orders, &gamepayv1.GetOrderReply{
			OrderNo:   order.OrderNo,
			UserId:    order.UserID,
			PayAmount: order.PayAmount,
			Status:    order.Status,
		})
	}

	return &gamepayv1.ListOrdersReply{
		Orders:   orders,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}, nil
}

func (a *GatewayService) CreateGamePayOrder(
	ctx context.Context,
	req *gamepayv1.CreateOrderRequest,
) (*gamepayv1.CreateOrderReply, error) {
	order, err := a.gamePayUC.CreateOrder(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	return &gamepayv1.CreateOrderReply{
		GameId:    order.GameId,
		OrderNo:   order.OrderNo,
		PayAmount: order.PayAmount,
		Status:    order.Status,
	}, nil
}
