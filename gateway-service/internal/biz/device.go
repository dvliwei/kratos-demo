/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  device
 * @Version: 1.0.0
 * @Date: 2026/06/08 11:22
 * @Update liwei 2026/6/8 11:22
 */

package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"
)

type DeviceUseCase struct {
	repo DeviceRepo
}
type Device struct {
	ID   uint64
	Name string
}
type DeviceRepo interface {
	GetDevice(ctx context.Context, userID uint64) (*Device, error)
}

func NewDeviceUseCase(repo DeviceRepo) *DeviceUseCase {
	return &DeviceUseCase{repo: repo}
}

func (a *DeviceUseCase) GetDevice(ctx context.Context, userID int64) (*Device, error) {
	if userID <= 0 {
		return nil, errors.BadRequest("USER_ID_INVALID", "user id is invalid")
	}
	device, err := a.repo.GetDevice(ctx, uint64(userID))
	if err != nil {
		return nil, err
	}
	return device, nil
}
