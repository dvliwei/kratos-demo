/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  device
 * @Version: 1.0.0
 * @Date: 2026/06/07 23:59
 * @Update liwei 2026/6/7 23:59
 */

package service

import (
	"context"

	devicev1 "device.service/api/device"
	"device.service/internal/biz"
)

type DeviceService struct {
	devicev1.UnimplementedDeviceServiceServer
	uc *biz.DeviceUsecase
}

func NewDeviceService(uc *biz.DeviceUsecase) *DeviceService {
	return &DeviceService{uc: uc}
}

func (s *DeviceService) GetDevice(ctx context.Context, in *devicev1.GetDeviceRequest) (*devicev1.GetDeviceResponse, error) {
	device, err := s.uc.GetDevice(ctx, in.GetId())
	if err != nil {
		return nil, err
	}
	return &devicev1.GetDeviceResponse{
		Id:   device.ID,
		Name: device.Name,
	}, nil
}
