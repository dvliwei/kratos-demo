/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  device
 * @Version: 1.0.0
 * @Date: 2026/06/07 23:59
 * @Update liwei 2026/6/7 23:59
 */

package biz

import "context"

type Device struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}
type DeviceRepo interface {
	// GetDevice 根据用户 ID 查询设备列表。
	GetDevice(ctx context.Context, userID uint64) (*Device, error)
	// SetDevice 设置设备信息。
	SetDevice(ctx context.Context, device *Device) error
}
type DeviceUsecase struct {
	repo DeviceRepo
}

func NewDeviceUsecase(repo DeviceRepo) *DeviceUsecase {
	return &DeviceUsecase{repo: repo}
}

func (dc *DeviceUsecase) GetDevice(ctx context.Context, id uint64) (*Device, error) {
	device, err := dc.repo.GetDevice(ctx, id)
	if err != nil {
		return nil, err
	}
	return device, nil
}
