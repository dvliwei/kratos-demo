package service

import (
	"context"
	"encoding/json"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	v1 "gameuser-service/api/gameuser/v1"
	"gameuser-service/internal/biz"
	"gameuser-service/internal/pkg/idgen"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type testRepo struct {
	biz.GameUserRepo
	patch map[string]any
}

func (r *testRepo) Get(context.Context, int64) (*biz.GameUser, error) {
	return &biz.GameUser{UserID: 101, Account: "g101", Password: "hidden-password", Token: "hidden-token", UserIdentificationNumber: "123456789012345678"}, nil
}
func (r *testRepo) Update(_ context.Context, id int64, fields map[string]any) (*biz.GameUser, error) {
	r.patch = fields
	return &biz.GameUser{UserID: id, LockStatus: fields["lock_status"].(int32)}, nil
}

func TestHTTPPatchPreservesExplicitZeroAndHidesCredentials(t *testing.T) {
	r := &testRepo{}
	g, _ := idgen.New(0)
	s := NewGameUserService(biz.NewGameUserUsecase(r, g), nil)
	h := khttp.NewServer()
	v1.RegisterGameUserHTTPServer(h, s)
	req := httptest.NewRequest("PATCH", "/v1/game_users/101", strings.NewReader(`{"lock_status":0}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 || r.patch["lock_status"] != int32(0) || len(r.patch) != 1 {
		t.Fatalf("patch status=%d fields=%v body=%s", w.Code, r.patch, w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/game_users/101", nil))
	if w.Code != 200 {
		t.Fatalf("get status=%d body=%s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if strings.Contains(body, "hidden-") || strings.Contains(body, "123456789012345678") {
		t.Fatal("credentials/identity leaked")
	}
	if !strings.Contains(body, "5678") {
		t.Fatal("identity suffix missing")
	}
	var payload map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/game_users/0", nil))
	if w.Code != 400 {
		t.Fatalf("invalid id status=%d", w.Code)
	}
}

func TestGRPCValidationStatus(t *testing.T) {
	g, _ := idgen.New(0)
	s := NewGameUserService(biz.NewGameUserUsecase(&testRepo{}, g), nil)
	lis := bufconn.Listen(1 << 20)
	srv := kgrpc.NewServer(kgrpc.DisableReflection())
	v1.RegisterGameUserServer(srv, s)
	go func() { _ = srv.Serve(lis) }()
	defer srv.Server.Stop()
	defer lis.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := v1.NewGameUserClient(conn)
	if _, err := client.GetGameUser(ctx, &v1.GetGameUserRequest{UserId: -1}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid id status: %v", err)
	}
	if _, err := client.UpdateGameUser(ctx, &v1.UpdateGameUserRequest{UserId: 1}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("empty patch status: %v", err)
	}
}
