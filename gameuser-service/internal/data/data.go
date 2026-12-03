package data

import (
	"context"
	"fmt"
	"time"

	"gameuser-service/internal/conf"
	drivermysql "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlog "gorm.io/gorm/logger"
)

var ProviderSet = wire.NewSet(NewData, NewGameUserRepo, NewGameUserLoginRepo)

type Data struct{ db *gorm.DB }

func NewData(c *conf.Data) (*Data, func(), error) {
	if c == nil || c.Database == nil || c.Database.Source == "" {
		return nil, nil, fmt.Errorf("GAMEUSER_MYSQL_DSN or data.database.source is required")
	}
	if c.Database.Driver != "mysql" {
		return nil, nil, fmt.Errorf("data.database.driver must be mysql")
	}
	dsn, err := drivermysql.ParseDSN(c.Database.Source)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid MySQL DSN: %w", err)
	}
	dsn.ParseTime = true
	if dsn.Timeout == 0 {
		dsn.Timeout = 3 * time.Second
	}
	if dsn.ReadTimeout == 0 {
		dsn.ReadTimeout = 5 * time.Second
	}
	if dsn.WriteTimeout == 0 {
		dsn.WriteTimeout = 5 * time.Second
	}
	// GORM's SQL logger may print passwords and identity data on failed writes.
	db, err := gorm.Open(mysql.Open(dsn.FormatDSN()), &gorm.Config{DisableAutomaticPing: true, Logger: gormlog.Default.LogMode(gormlog.Silent)})
	if err != nil {
		return nil, nil, fmt.Errorf("open gameuser database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	sqlDB.SetMaxOpenConns(32)
	sqlDB.SetMaxIdleConns(8)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("ping gameuser database: %w", err)
	}
	return &Data{db: db}, func() { _ = sqlDB.Close() }, nil
}
