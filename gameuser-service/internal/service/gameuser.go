package service

import (
	"context"
	"time"

	v1 "gameuser-service/api/gameuser/v1"
	"gameuser-service/internal/biz"
	"github.com/google/wire"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var ProviderSet = wire.NewSet(NewGameUserService)

type GameUserService struct {
	v1.UnimplementedGameUserServer
	uc    *biz.GameUserUsecase
	login *biz.GameUserLoginUsecase
}

func NewGameUserService(uc *biz.GameUserUsecase, login *biz.GameUserLoginUsecase) *GameUserService {
	return &GameUserService{uc: uc, login: login}
}

func (s *GameUserService) LoginGameUser(ctx context.Context, in *v1.LoginGameUserRequest) (*v1.LoginGameUserReply, error) {
	result, err := s.login.Login(ctx, biz.LoginInput{Account: in.GetAccount(), Password: in.GetPassword(), UserID: in.UserId})
	if err != nil {
		return nil, err
	}
	return &v1.LoginGameUserReply{UserId: result.UserID, Account: result.Account, NickName: result.NickName, Token: result.Token, ExpiresAt: result.ExpiresAt}, nil
}

func (s *GameUserService) CreateGameUser(ctx context.Context, in *v1.CreateGameUserRequest) (*v1.CreateGameUserReply, error) {
	u, password, err := s.uc.Create(ctx, &biz.GameUser{FGameID: in.GetFgameId(), PromotesID: in.GetPromotesId(), PromoteAccount: in.GetPromoteAccount(),
		FRegisterWay: in.GetFregisterWay(), RegisterIP: in.GetRegisterIp(), SDKVersion: in.GetSdkVersion(), NickName: in.GetNickName(), HeadImg: in.GetHeadImg()})
	if err != nil {
		return nil, err
	}
	return &v1.CreateGameUserReply{User: userReply(u), InitialPassword: password}, nil
}
func (s *GameUserService) GetGameUser(ctx context.Context, in *v1.GetGameUserRequest) (*v1.GameUserReply, error) {
	u, err := s.uc.Get(ctx, in.GetUserId())
	if err != nil {
		return nil, err
	}
	return &v1.GameUserReply{User: userReply(u)}, nil
}
func (s *GameUserService) ListGameUsers(ctx context.Context, in *v1.ListGameUsersRequest) (*v1.ListGameUsersReply, error) {
	users, next, err := s.uc.List(ctx, biz.ListQuery{Size: in.GetPageSize(), BeforeID: in.GetBeforeUserId(), Search: searchInput(in.GetSearch())})
	if err != nil {
		return nil, err
	}
	out := &v1.ListGameUsersReply{Users: make([]*v1.GameUserInfo, 0, len(users)), NextBeforeUserId: next}
	for _, u := range users {
		out.Users = append(out.Users, userReply(u))
	}
	return out, nil
}
func (s *GameUserService) CountGameUsers(ctx context.Context, in *v1.CountGameUsersRequest) (*v1.CountGameUsersReply, error) {
	total, err := s.uc.Count(ctx, searchInput(in.GetSearch()))
	if err != nil {
		return nil, err
	}
	return &v1.CountGameUsersReply{Total: total}, nil
}
func (s *GameUserService) UpdateGameUser(ctx context.Context, in *v1.UpdateGameUserRequest) (*v1.GameUserReply, error) {
	fields := map[string]any{}
	// Range visits present optional fields, including explicit 0 and empty strings.
	in.ProtoReflect().Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if f.HasOptionalKeyword() {
			fields[string(f.Name())] = v.Interface()
		}
		return true
	})
	u, err := s.uc.Update(ctx, in.GetUserId(), fields)
	if err != nil {
		return nil, err
	}
	return &v1.GameUserReply{User: userReply(u)}, nil
}
func (s *GameUserService) DeleteGameUser(ctx context.Context, in *v1.GetGameUserRequest) (*v1.DeleteGameUserReply, error) {
	if err := s.uc.Delete(ctx, in.GetUserId()); err != nil {
		return nil, err
	}
	return &v1.DeleteGameUserReply{}, nil
}
func searchInput(in *v1.GameUserSearch) biz.Search {
	if in == nil {
		return biz.Search{}
	}
	return biz.Search{UserID: in.UserId, Account: in.GetAccount(), FGameID: in.FgameId, PromotesID: in.PromotesId, LockStatus: in.LockStatus, StatusType: in.StatusType}
}
func timestamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}
func maskIdentity(value string) string {
	if value == "" {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= 4 {
		return "****"
	}
	return "****" + string(runes[len(runes)-4:])
}
func userReply(u *biz.GameUser) *v1.GameUserInfo {
	return &v1.GameUserInfo{Id: u.ID, UserId: u.UserID, Account: u.Account, PromotesId: u.PromotesID, PromoteAccount: u.PromoteAccount, FgameId: u.FGameID,
		AntiAddiction: u.AntiAddiction, LockStatus: u.LockStatus, AgeStatus: u.AgeStatus, UserName: u.UserName, UserIdentificationNumber: maskIdentity(u.UserIdentificationNumber),
		FregisterWay: u.FRegisterWay, RegisterWay: u.RegisterWay, StatusType: u.StatusType, RegisterIp: u.RegisterIP, RegisterTime: u.RegisterTime, SdkVersion: u.SDKVersion,
		NickName: u.NickName, HeadImg: u.HeadImg, DebugStatus: u.DebugStatus, GameDebugStatus: u.GameDebugStatus, H5PayStatus: u.H5PayStatus, IdcardPi: u.IDCardPI,
		CreatedAt: timestamp(u.CreatedAt), UpdatedAt: timestamp(u.UpdatedAt)}
}
