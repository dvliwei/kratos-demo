package data

import (
	"context"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	v1 "gameuser-service/api/gameuser/v1"
	gatev1 "gateway-service/api/gateway/v1"
	"gateway-service/internal/biz"
	"gateway-service/internal/pkg/requestid"
	"gateway-service/internal/service"
	"github.com/go-kratos/kratos/v2/errors"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

type gameLoginRPC struct{ v1.UnimplementedGameUserServer }

func (*gameLoginRPC) LoginGameUser(ctx context.Context, in *v1.LoginGameUserRequest) (*v1.LoginGameUserReply, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if in.Account != "g101" || (in.UserId != nil && *in.UserId != 101) || len(md.Get(requestid.MetadataKey)) != 1 || md.Get(requestid.MetadataKey)[0] != "login-request" {
		return nil, errors.BadRequest("TEST_INVALID_INPUT", "login fields or request ID lost")
	}
	if in.Password != "pass" {
		return nil, errors.Unauthorized("GAME_USER_INVALID_CREDENTIALS", "invalid account or password")
	}
	return &v1.LoginGameUserReply{UserId: 101, Account: "g101", NickName: "player", Token: "player-token", ExpiresAt: 1900000000}, nil
}

func TestGameUserHTTPLoginThroughGRPC(t *testing.T) {
	lis := bufconn.Listen(1 << 20)
	backend := kgrpc.NewServer(kgrpc.DisableReflection())
	v1.RegisterGameUserServer(backend, &gameLoginRPC{})
	go func() { _ = backend.Serve(lis) }()
	defer backend.Server.Stop()
	defer lis.Close()
	conn, err := grpc.NewClient("passthrough:///gameusers", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	repo := &gameUserRepo{client: v1.NewGameUserClient(conn)}
	app := service.NewGatewayService(nil, nil, nil, biz.NewGameUserUseCase(repo), nil)
	h := khttp.NewServer()
	gatev1.RegisterGatewayServiceHTTPServer(h, app)
	for _, tt := range []struct {
		body string
		code int
	}{
		{`{"account":"g101","password":"pass","user_id":"101"}`, 200},
		{`{"account":"g101","password":"pass"}`, 200},
		{`{"account":"g101","password":"wrong","user_id":"101"}`, 401},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		req := httptest.NewRequest("POST", "/v1/game_users/login", strings.NewReader(tt.body)).WithContext(requestid.NewContext(ctx, "login-request"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		cancel()
		if w.Code != tt.code {
			t.Fatalf("status=%d body=%s want=%d", w.Code, w.Body.String(), tt.code)
		}
		if tt.code == 200 && (!strings.Contains(w.Body.String(), "player-token") || !strings.Contains(w.Body.String(), `"userId":"101"`)) {
			t.Fatalf("login reply lost fields: %s", w.Body.String())
		}
	}
}
