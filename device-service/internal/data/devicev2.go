/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  devicev2
 * @Version: 1.0.0
 * @Date: 2026/12/03 16:08
 * @Update liwei 2026/12/3 16:08
 */

package data

import (
	"context"

	"device.service/internal/biz"
)

type deviceV2 struct {
}

func NewDeviceV2Repo() biz.DeviceRepo {
	return &deviceV2{}
}

func (d *deviceV2) GetDevice(ctx context.Context, id uint64) (*biz.Device, error) {
	return nil, nil
}

func (d *deviceV2) SetDevice(ctx context.Context, device *biz.Device) error {
	return nil
}
