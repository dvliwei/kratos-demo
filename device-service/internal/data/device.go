/**
 * @Title
 * @Author: liwei
 * @Description:  TODO
 * @File:  device
 * @Version: 1.0.0
 * @Date: 2026/06/07 23:59
 * @Update liwei 2026/6/7 23:59
 */

package data

import (
	"context"
	"fmt"
	"time"

	"device.service/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type deviceRepo struct {
	log   *log.Helper
	db    *gorm.DB
	redis *redis.Client
}

type DeviceModel struct {
	ID                 uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	CreatedAt          time.Time `gorm:"column:created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
	DeletedAt          time.Time `gorm:"column:deleted_at;index"`
	UserID             uint64    `gorm:"column:user_id;not null;comment:用户id"`
	AdID               string    `gorm:"column:adid;not null;comment:adjust 唯一标示id"`
	IDFA               string    `gorm:"column:idfa;default:'';comment:adjust Ios设备id"`
	IDFV               string    `gorm:"column:idfv;default:'';comment:adjust Ios设备唯一标示符"`
	AndroidID          string    `gorm:"column:android_id;default:'';comment:adjust 安卓设备id"`
	GPSAdID            string    `gorm:"column:gps_adid;default:'';comment:adjust 谷歌商店id"`
	AdjustAppToken     string    `gorm:"column:adjust_app_token;default:'';not null;comment:adjust 项目标示符"`
	OSType             string    `gorm:"column:os_type;default:'';comment:系统ios/andirod"`
	PhoneModel         string    `gorm:"column:phone_model;default:'';comment:型号"`
	PhoneResolution    string    `gorm:"column:phone_resolution;default:'';comment:分辨率"`
	PhoneRAM           string    `gorm:"column:phone_ram;default:'';comment:内存"`
	PhoneSystemVersion string    `gorm:"column:phone_system_version;default:'';comment:系统版本"`
	AppID              string    `gorm:"column:app_id;default:'';comment:app编号"`
	DeviceID           string    `gorm:"column:device_id;default:'';not null;comment:设备id"`
	AdjustPushStatus   int       `gorm:"column:adjust_push_status;default:0;not null;comment:推送状态 1推送成功0未推送2推送失败"`
}

// 用户ID/100的余数作为表名后缀
func (DeviceModel) TableName(userID uint64) (tableName string) {
	return fmt.Sprintf("tab_user_devices_%d", userID%100)
}

func NewDeviceRepo(d *Data, logger log.Logger) biz.DeviceRepo {
	return &deviceRepo{
		log: log.NewHelper(logger),
		db:  d.DB(),
	}
}
func (r *deviceRepo) GetDevice(ctx context.Context, userID uint64) (*biz.Device, error) {
	var model DeviceModel
	err := r.db.WithContext(ctx).
		Table(model.TableName(userID)).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		First(&model).Error
	if err != nil {
		return nil, err
	}
	return &biz.Device{ID: model.ID, Name: model.AdID}, nil
}

func (r *deviceRepo) SetDevice(ctx context.Context, device *biz.Device) error {
	return nil
}

// DeviceModel 与 TableName 原样保留
