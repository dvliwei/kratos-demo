/**
* @Title
* @Author: liwei
* @Description:  负责“业务编排”
*  比如校验 id、决定调用哪个下游服务、组装业务结
* @File:  user.go
* @Version: 1.0.0
* @Date: 2026/05/29 21:18
* @Update liwei 2026/5/29 21:18
 */

package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"
)

type User struct {
	ID    int64
	Name  string
	Email string
}

type SearchUser struct {
	Name  string
	Email string
}

type UserRepo interface {
	GetUser(ctx context.Context, userID int64) (*User, error)
	ListUsersWithPage(ctx context.Context, page, pageSize int, search *SearchUser) ([]*User, int64, error)
	Login(ctx context.Context, email string, password string) (*string, *string, error)
	GetUserCount(ctx context.Context) (uint64, error)
	UpdateUserName(ctx context.Context, id int64, name string) (uint64, string, error)
	CreateUser(ctx context.Context, name, email, password string) (uint64, error)
}
type UserUseCase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUseCase {
	return &UserUseCase{repo: repo}
}
func (a *UserUseCase) GetUser(ctx context.Context, userID int64) (*User, error) {
	if userID <= 0 {
		return nil, errors.BadRequest("USER_ID_INVALID", "user id is invalid")
	}
	return a.repo.GetUser(ctx, userID)
}

func (a *UserUseCase) ListUsersWithPage(ctx context.Context, page, pageSize int, search *SearchUser) ([]*User, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return a.repo.ListUsersWithPage(ctx, page, pageSize, search)
}

func (a *UserUseCase) Login(ctx context.Context, email string, password string) (*string, *string, error) {
	if email == "" || password == "" {
		return nil, nil, errors.BadRequest("USER_EMAIL_INVALID", "email or password is empty")
	}
	return a.repo.Login(ctx, email, password)
}

func (a *UserUseCase) GetUserCount(ctx context.Context) (uint64, error) {
	return a.repo.GetUserCount(ctx)
}

// UpdateUserName 更新用户姓名
func (a *UserUseCase) UpdateUserName(ctx context.Context, id int64, name string) (uint64, string, error) {
	if id <= 0 || name == "" {
		return 0, "", errors.BadRequest("USER_ID_INVALID", "user id or name is required")
	}
	return a.repo.UpdateUserName(ctx, id, name)
}

// CreateUser 创建用户
func (a *UserUseCase) CreateUser(ctx context.Context, name, email, password string) (uint64, error) {
	if name == "" || email == "" || password == "" {
		return 0, errors.BadRequest("USER_NAME_INVALID", "name, email, or password is empty")
	}
	return a.repo.CreateUser(ctx, name, email, password)
}
