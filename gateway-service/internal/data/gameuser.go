package data

import (
	"context"
	"time"

	gameuserv1 "gameuser-service/api/gameuser/v1"
	"gateway-service/internal/biz"
	"gateway-service/internal/conf"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
)

type gameUserRepo struct{ client gameuserv1.GameUserClient }

func NewGameUserRepo(clients *conf.Clients) (biz.GameUserRepo, func(), error) {
	endpoint := "127.0.0.1:9500"
	if clients.GetGameUser().GetEndpoint() != "" {
		endpoint = clients.GameUser.Endpoint
	}
	conn, err := kgrpc.DialInsecure(context.Background(), kgrpc.WithEndpoint(endpoint), kgrpc.WithTimeout(2*time.Second), kgrpc.WithMiddleware(recovery.Recovery(), tracing.Client()))
	if err != nil {
		return nil, nil, err
	}
	return &gameUserRepo{client: gameuserv1.NewGameUserClient(conn)}, func() { _ = conn.Close() }, nil
}
func (r *gameUserRepo) LoginGameUser(ctx context.Context, account, password string, userID *int64) (*biz.GameUserLogin, error) {
	resp, err := r.client.LoginGameUser(withRequestID(ctx), &gameuserv1.LoginGameUserRequest{Account: account, Password: password, UserId: userID})
	if err != nil {
		return nil, err
	}
	return &biz.GameUserLogin{UserID: resp.UserId, Account: resp.Account, NickName: resp.NickName, Token: resp.Token, ExpiresAt: resp.ExpiresAt}, nil
}
