/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  device
 * @Version: 1.0.0
 * @Date: 2026/06/08 11:23
 * @Update liwei 2026/6/8 11:23
 */

package data

import (
	"context"
	"gateway-service/internal/biz"
	"gateway-service/internal/conf"

	devicev1 "device.service/api/device"
	"github.com/go-kratos/kratos/v2/log"
)

type deviceRepo struct {
	client devicev1.DeviceServiceClient
	logger *log.Helper
}

func NewDeviceRepo(clients *conf.Clients, logger log.Logger) biz.DeviceRepo {
	endpoint := "127.0.0.1:9400"
	if clients != nil && clients.GetDevice().GetEndpoint() != "" {
		endpoint = clients.GetDevice().GetEndpoint()
	}
	conn := dialInsecure(endpoint)
	return &deviceRepo{
		client: devicev1.NewDeviceServiceClient(conn),
		logger: log.NewHelper(logger),
	}
}

func (r *deviceRepo) GetDevice(ctx context.Context, userID uint64) (*biz.Device, error) {
	ctx = withRequestID(ctx)
	resp, err := r.client.GetDevice(ctx, &devicev1.GetDeviceRequest{
		Id: userID,
	})
	if err != nil {
		return nil, err
	}
	return &biz.Device{
		ID:   resp.Id,
		Name: resp.Name,
	}, nil
}
