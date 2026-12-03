package biz

import (
	"context"
	"gameuser-service/internal/pkg/idgen"
	"strings"
	"testing"
)

type memoryRepo struct {
	GameUserRepo
	user  *GameUser
	query ListQuery
	rows  []*GameUser
}

func (r *memoryRepo) Create(_ context.Context, u *GameUser) error { r.user = u; return nil }
func (r *memoryRepo) List(_ context.Context, q ListQuery) ([]*GameUser, error) {
	r.query = q
	return r.rows, nil
}

func TestCreateGeneratesCredentials(t *testing.T) {
	r := &memoryRepo{}
	g, _ := idgen.New(1)
	uc := NewGameUserUsecase(r, g)
	u, password, err := uc.Create(context.Background(), &GameUser{FGameID: 5, NickName: "玩家"})
	if err != nil {
		t.Fatal(err)
	}
	if u.UserID <= 0 || u.Account != "g"+formatID(u.UserID) || len(password) != 32 || r.user.Password != password || u.RegisterTime == 0 {
		t.Fatalf("invalid generated player: user_id=%d account=%s", u.UserID, u.Account)
	}
}

func TestInputValidation(t *testing.T) {
	r := &memoryRepo{}
	g, _ := idgen.New(1)
	uc := NewGameUserUsecase(r, g)
	for _, u := range []*GameUser{nil, {FGameID: -1}, {NickName: strings.Repeat("玩", 33)}, {RegisterIP: "not-an-ip"}, {FRegisterWay: 128}} {
		if _, _, err := uc.Create(context.Background(), u); err == nil {
			t.Fatalf("accepted invalid create %+v", u)
		}
	}
	for _, patch := range []map[string]any{nil, {"account": "other"}, {"password": "secret"}, {"nick_name": strings.Repeat("a", 33)}, {"lock_status": int32(128)}, {"h5_pay_status": int32(2)}, {"nick_name": 42}} {
		if _, err := uc.Update(context.Background(), 1, patch); err == nil {
			t.Fatalf("accepted invalid patch %+v", patch)
		}
	}
	if _, err := uc.Get(context.Background(), 0); err == nil {
		t.Fatal("accepted zero id")
	}
}

func TestPaginationBoundsAndCursor(t *testing.T) {
	r := &memoryRepo{rows: []*GameUser{{UserID: 500}, {UserID: 400}, {UserID: 300}}}
	g, _ := idgen.New(1)
	uc := NewGameUserUsecase(r, g)
	users, next, err := uc.List(context.Background(), ListQuery{Size: 2, BeforeID: 600})
	if err != nil || len(users) != 2 || next != 400 || r.query.Size != 3 {
		t.Fatalf("page len=%d next=%d err=%v", len(users), next, err)
	}
	for _, q := range []ListQuery{{Size: 101}, {BeforeID: -1}, {Search: Search{UserID: ptrInt64(0)}}, {Search: Search{LockStatus: ptrInt32(128)}}} {
		if _, _, err := uc.List(context.Background(), q); err == nil {
			t.Fatalf("accepted invalid query %+v", q)
		}
	}
}
func ptrInt64(v int64) *int64 { return &v }
func ptrInt32(v int32) *int32 { return &v }
