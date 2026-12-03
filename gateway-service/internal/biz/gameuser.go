package biz

import "context"

type GameUserLogin struct {
	UserID    int64
	Account   string
	NickName  string
	Token     string
	ExpiresAt int64
}
type GameUserRepo interface {
	LoginGameUser(context.Context, string, string, *int64) (*GameUserLogin, error)
}
type GameUserUseCase struct{ repo GameUserRepo }

func NewGameUserUseCase(repo GameUserRepo) *GameUserUseCase { return &GameUserUseCase{repo: repo} }
func (uc *GameUserUseCase) Login(ctx context.Context, account, password string, userID *int64) (*GameUserLogin, error) {
	// gameuser-service owns credential validation and player session policy.
	return uc.repo.LoginGameUser(ctx, account, password, userID)
}
