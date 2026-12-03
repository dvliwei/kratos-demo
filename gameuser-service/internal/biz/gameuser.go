package biz

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/netip"
	"strconv"
	"time"
	"unicode/utf8"

	"gameuser-service/internal/pkg/idgen"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewGameUserUsecase, NewGameUserLoginUsecase)

type GameUser struct {
	ID                       uint32
	CreatedAt                *time.Time
	UpdatedAt                *time.Time
	UserID                   int64
	Account                  string
	Password                 string
	PromotesID               int32
	PromoteAccount           string
	FGameID                  int32
	AntiAddiction            int32
	LockStatus               int32
	AgeStatus                int32
	UserName                 string
	UserIdentificationNumber string
	FRegisterWay             int32
	RegisterWay              int32
	StatusType               int32
	RegisterIP               string
	RegisterTime             int64
	Token                    string
	SDKVersion               string
	NickName                 string
	HeadImg                  string
	DebugStatus              int32
	GameDebugStatus          int32
	H5PayStatus              int32
	IDCardPI                 string
}

type Search struct {
	UserID     *int64
	Account    string
	FGameID    *int32
	PromotesID *int32
	LockStatus *int32
	StatusType *int32
}
type ListQuery struct {
	Size     uint32
	BeforeID int64
	Search   Search
}
type GameUserRepo interface {
	Create(context.Context, *GameUser) error
	Get(context.Context, int64) (*GameUser, error)
	List(context.Context, ListQuery) ([]*GameUser, error)
	Count(context.Context, Search) (int64, error)
	Update(context.Context, int64, map[string]any) (*GameUser, error)
	Delete(context.Context, int64) error
}
type GameUserUsecase struct {
	repo GameUserRepo
	ids  *idgen.Generator
}

func NewGameUserUsecase(repo GameUserRepo, ids *idgen.Generator) *GameUserUsecase {
	return &GameUserUsecase{repo: repo, ids: ids}
}
func formatID(id int64) string { return strconv.FormatInt(id, 10) }

func (uc *GameUserUsecase) Create(ctx context.Context, input *GameUser) (*GameUser, string, error) {
	if input == nil {
		return nil, "", errors.BadRequest("PLAYER_INVALID", "player is required")
	}
	if err := validateFields(map[string]any{
		"fgame_id": input.FGameID, "promotes_id": input.PromotesID, "promote_account": input.PromoteAccount,
		"fregister_way": input.FRegisterWay, "sdk_version": input.SDKVersion, "nick_name": input.NickName, "head_img": input.HeadImg,
	}); err != nil {
		return nil, "", err
	}
	if input.RegisterIP != "" {
		if _, err := netip.ParseAddr(input.RegisterIP); err != nil {
			return nil, "", errors.BadRequest("REGISTER_IP_INVALID", "register_ip must be an IP address")
		}
	}
	id, err := uc.ids.Next()
	if err != nil {
		return nil, "", errors.ServiceUnavailable("PLAYER_ID_UNAVAILABLE", "cannot allocate player ID; retry later")
	}
	var secret [16]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return nil, "", errors.InternalServer("PLAYER_CREATE_FAILED", "cannot generate credentials")
	}
	password := hex.EncodeToString(secret[:])
	// Only accept creation fields; identity and credentials always come from this service.
	u := &GameUser{UserID: id, Account: "g" + formatID(id), Password: password, FGameID: input.FGameID, PromotesID: input.PromotesID,
		PromoteAccount: input.PromoteAccount, FRegisterWay: input.FRegisterWay, RegisterWay: input.FRegisterWay,
		RegisterIP: input.RegisterIP, RegisterTime: time.Now().Unix(), SDKVersion: input.SDKVersion, NickName: input.NickName, HeadImg: input.HeadImg}
	if err := uc.repo.Create(ctx, u); err != nil {
		return nil, "", err
	}
	return u, password, nil
}
func validateID(id int64) error {
	if id <= 0 {
		return errors.BadRequest("USER_ID_INVALID", "user_id must be positive")
	}
	return nil
}
func (uc *GameUserUsecase) Get(ctx context.Context, id int64) (*GameUser, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	return uc.repo.Get(ctx, id)
}
func (uc *GameUserUsecase) List(ctx context.Context, q ListQuery) ([]*GameUser, int64, error) {
	if q.Size > 100 || q.BeforeID < 0 {
		return nil, 0, errors.BadRequest("PAGE_INVALID", "page_size must be at most 100 and cursor must be nonnegative")
	}
	if err := validateSearch(q.Search); err != nil {
		return nil, 0, err
	}
	if q.Size == 0 {
		q.Size = 20
	}
	size := q.Size
	q.Size++
	users, err := uc.repo.List(ctx, q)
	if err != nil {
		return nil, 0, err
	}
	var next int64
	if len(users) > int(size) {
		users = users[:size]
		next = users[len(users)-1].UserID
	}
	return users, next, nil
}
func (uc *GameUserUsecase) Count(ctx context.Context, s Search) (int64, error) {
	if err := validateSearch(s); err != nil {
		return 0, err
	}
	return uc.repo.Count(ctx, s)
}
func validateSearch(s Search) error {
	if s.UserID != nil {
		if err := validateID(*s.UserID); err != nil {
			return err
		}
	}
	if !utf8.ValidString(s.Account) || utf8.RuneCountInString(s.Account) > 32 {
		return errors.BadRequest("ACCOUNT_INVALID", "account exceeds 32 characters")
	}
	fields := map[string]any{}
	if s.FGameID != nil {
		fields["fgame_id"] = *s.FGameID
	}
	if s.PromotesID != nil {
		fields["promotes_id"] = *s.PromotesID
	}
	if s.LockStatus != nil {
		fields["lock_status"] = *s.LockStatus
	}
	if s.StatusType != nil {
		fields["status_type"] = *s.StatusType
	}
	return validateFields(fields)
}
func (uc *GameUserUsecase) Update(ctx context.Context, id int64, fields map[string]any) (*GameUser, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return nil, errors.BadRequest("PATCH_EMPTY", "at least one update field is required")
	}
	if _, ok := fields["fregister_way"]; ok {
		return nil, errors.BadRequest("FIELD_IMMUTABLE", "fregister_way cannot be changed")
	}
	if err := validateFields(fields); err != nil {
		return nil, err
	}
	return uc.repo.Update(ctx, id, fields)
}
func (uc *GameUserUsecase) Delete(ctx context.Context, id int64) error {
	if err := validateID(id); err != nil {
		return err
	}
	return uc.repo.Delete(ctx, id)
}

func validateFields(fields map[string]any) error {
	for name, value := range fields {
		var limit int
		switch name {
		case "promote_account":
			limit = 30
		case "user_name":
			limit = 100
		case "user_identification_number", "sdk_version", "nick_name", "idcard_pi":
			limit = 32
		case "head_img":
			limit = 500
		case "promotes_id", "fgame_id", "anti_addiction", "lock_status", "age_status", "fregister_way", "register_way", "status_type", "debug_status", "game_debug_status", "h5_pay_status":
			v, ok := value.(int32)
			max := int32(127)
			if name == "promotes_id" || name == "fgame_id" {
				max = 2147483647
			}
			if name == "debug_status" || name == "game_debug_status" || name == "h5_pay_status" {
				max = 1
			}
			if !ok || v < 0 || v > max {
				return errors.BadRequest("FIELD_INVALID", name+" is outside its supported range")
			}
			continue
		default:
			return errors.BadRequest("FIELD_INVALID", "unsupported update field")
		}
		v, ok := value.(string)
		if !ok || !utf8.ValidString(v) || utf8.RuneCountInString(v) > limit {
			return errors.BadRequest("FIELD_INVALID", name+" exceeds its supported length")
		}
	}
	return nil
}
