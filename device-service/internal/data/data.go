package data

import (
	"device.service/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var ProviderSet = wire.NewSet(NewData, NewGreeterRepo, NewDeviceRepo)

type Data struct {
	db *gorm.DB
}

func (d *Data) DB() *gorm.DB { return d.db }

func NewData(c *conf.Data) (*Data, func(), error) {
	db, err := gorm.Open(mysql.Open(c.GetDatabase().GetSource()), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() {
		log.Info("closing the data resources")
		sqlDB, err := db.DB()
		if err != nil {
			log.Errorf("get database connection failed: %v", err)
			return
		}
		if err := sqlDB.Close(); err != nil {
			log.Errorf("close database failed: %v", err)
		}
	}
	return &Data{db: db}, cleanup, nil
}
