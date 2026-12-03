package biz

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"gameuser-service/internal/conf"
	"github.com/go-kratos/kratos/v2/errors"
)

type LoginInput struct {
	Account  string
	Password string
	UserID   *int64
}
type LoginResult struct {
	UserID    int64
	Account   string
	NickName  string
	Token     string
	ExpiresAt int64
}
type GameUserLoginRepo interface {
	FindForLogin(context.Context, string, *int64) (*GameUser, error)
	SaveLoginToken(context.Context, *GameUser, string) error
}
type GameUserLoginUsecase struct {
	repo   GameUserLoginRepo
	secret []byte
	ttl    int64
}

func NewGameUserLoginUsecase(repo GameUserLoginRepo, c *conf.Auth) (*GameUserLoginUsecase, error) {
	if len(c.GetJwtSecret()) < 32 {
		return nil, fmt.Errorf("GAMEUSER_JWT_SECRET or auth.jwt_secret must contain at least 32 bytes")
	}
	ttl := c.GetExpireSeconds()
	if ttl == 0 {
		ttl = 86400
	}
	if ttl < 1 || ttl > 30*86400 {
		return nil, fmt.Errorf("auth.expire_seconds must be between 1 and 2592000")
	}
	return &GameUserLoginUsecase{repo: repo, secret: []byte(c.JwtSecret), ttl: ttl}, nil
}
func (uc *GameUserLoginUsecase) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	if strings.TrimSpace(in.Account) == "" || !utf8.ValidString(in.Account) || utf8.RuneCountInString(in.Account) > 32 || in.Password == "" || !utf8.ValidString(in.Password) || utf8.RuneCountInString(in.Password) > 32 {
		return nil, errors.BadRequest("GAME_USER_CREDENTIALS_INVALID", "account and password are required and must not exceed 32 characters")
	}
	if in.UserID != nil {
		if err := validateID(*in.UserID); err != nil {
			return nil, err
		}
	}
	u, err := uc.repo.FindForLogin(ctx, in.Account, in.UserID)
	if err != nil {
		return nil, err
	}
	// Existing server-generated random credentials are stored in varchar(32).
	// Do not infer or apply a legacy MD5/password format from the column length.
	if u == nil || subtle.ConstantTimeCompare([]byte(u.Password), []byte(in.Password)) != 1 {
		return nil, errors.Unauthorized("GAME_USER_INVALID_CREDENTIALS", "invalid account or password")
	}
	if u.LockStatus != 0 {
		return nil, errors.Forbidden("GAME_USER_LOCKED", "player is locked")
	}
	now := time.Now().Unix()
	expires := now + uc.ttl
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, errors.InternalServer("GAME_USER_LOGIN_FAILED", "cannot generate login token")
	}
	claims := struct {
		UserID   int64  `json:"user_id"`
		Issuer   string `json:"iss"`
		Audience string `json:"aud"`
		Issued   int64  `json:"iat"`
		Expiry   int64  `json:"exp"`
		JTI      string `json:"jti"`
	}{u.UserID, "gameuser-service", "game-player", now, expires, hex.EncodeToString(nonce[:])}
	body, err := json.Marshal(claims)
	if err != nil {
		return nil, errors.InternalServer("GAME_USER_LOGIN_FAILED", "cannot encode login token")
	}
	unsigned := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + base64.RawURLEncoding.EncodeToString(body)
	mac := hmac.New(sha256.New, uc.secret)
	_, _ = mac.Write([]byte(unsigned))
	token := unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if err := uc.repo.SaveLoginToken(ctx, u, token); err != nil {
		return nil, err
	}
	return &LoginResult{UserID: u.UserID, Account: u.Account, NickName: u.NickName, Token: token, ExpiresAt: expires}, nil
}
