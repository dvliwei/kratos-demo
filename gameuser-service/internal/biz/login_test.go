package biz

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gameuser-service/internal/conf"
	"github.com/go-kratos/kratos/v2/errors"
)

type loginRepo struct {
	user  *GameUser
	saved string
	err   error
}

func (r *loginRepo) FindForLogin(context.Context, string, *int64) (*GameUser, error) {
	return r.user, r.err
}
func (r *loginRepo) SaveLoginToken(_ context.Context, _ *GameUser, token string) error {
	r.saved = token
	return r.err
}

func newLoginForTest(t *testing.T, r *loginRepo) *GameUserLoginUsecase {
	t.Helper()
	uc, err := NewGameUserLoginUsecase(r, &conf.Auth{JwtSecret: strings.Repeat("s", 32), ExpireSeconds: 3600})
	if err != nil {
		t.Fatal(err)
	}
	return uc
}
func TestPlayerLoginIssuesIsolatedExpiringToken(t *testing.T) {
	r := &loginRepo{user: &GameUser{UserID: 101, Account: "g101", NickName: "player", Password: "initial-password"}}
	uc := newLoginForTest(t, r)
	result, err := uc.Login(context.Background(), LoginInput{Account: "g101", Password: "initial-password"})
	if err != nil {
		t.Fatal(err)
	}
	if result.UserID != 101 || result.Account != "g101" || result.Token == "" || r.saved != result.Token {
		t.Fatal("invalid login result")
	}
	parts := strings.Split(result.Token, ".")
	if len(parts) != 3 {
		t.Fatal("not a JWT")
	}
	mac := hmac.New(sha256.New, []byte(strings.Repeat("s", 32)))
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		t.Fatal("invalid HS256 signature")
	}
	if len(result.Token) > 500 {
		t.Fatal("token exceeds database column")
	}
	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var claims struct {
		UserID   int64  `json:"user_id"`
		Audience string `json:"aud"`
		Issuer   string `json:"iss"`
		Expiry   int64  `json:"exp"`
		JTI      string `json:"jti"`
	}
	if err := json.Unmarshal(data, &claims); err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 101 || claims.Audience != "game-player" || claims.Issuer != "gameuser-service" || claims.JTI == "" || claims.Expiry != result.ExpiresAt || claims.Expiry < time.Now().Unix()+3500 {
		t.Fatalf("invalid claims %+v", claims)
	}
	again, err := uc.Login(context.Background(), LoginInput{Account: "g101", Password: "initial-password"})
	if err != nil || again.Token == result.Token {
		t.Fatal("repeated login did not rotate token")
	}
}
func TestPlayerLoginRejectsCredentialsAndLockedPlayers(t *testing.T) {
	for _, tt := range []struct {
		name  string
		user  *GameUser
		input LoginInput
		code  int
	}{
		{"blank", &GameUser{}, LoginInput{}, 400},
		{"long password", &GameUser{}, LoginInput{Account: "g1", Password: strings.Repeat("p", 33)}, 400},
		{"invalid id", &GameUser{}, LoginInput{Account: "g1", Password: "pass", UserID: ptrInt64(0)}, 400},
		{"wrong password", &GameUser{UserID: 1, Password: "pass"}, LoginInput{Account: "g1", Password: "wrong"}, 401},
		{"locked", &GameUser{UserID: 1, Password: "pass", LockStatus: 1}, LoginInput{Account: "g1", Password: "pass"}, 403},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &loginRepo{user: tt.user}
			uc := newLoginForTest(t, r)
			if _, err := uc.Login(context.Background(), tt.input); errors.Code(err) != tt.code {
				t.Fatalf("got %v want %d", err, tt.code)
			}
			if r.saved != "" {
				t.Fatal("saved session on failed login")
			}
		})
	}
	if _, err := NewGameUserLoginUsecase(&loginRepo{}, &conf.Auth{JwtSecret: "short"}); err == nil {
		t.Fatal("accepted short signing key")
	}
}
