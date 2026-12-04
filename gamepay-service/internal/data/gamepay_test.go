package data

import (
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"

	v1 "gamepay-service/api/gamepay/v1"
	"gamepay-service/internal/pkg/idgen"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlog "gorm.io/gorm/logger"
)

func newDryRunOrderRepo(t *testing.T, observe func(*gorm.DB)) *gamePayRepo {
	t.Helper()
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN: "review:review@tcp(127.0.0.1:1)/review", SkipInitializeWithVersion: true,
	}), &gorm.Config{
		DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true,
		Logger: gormlog.Default.LogMode(gormlog.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.Callback().Create().Before("gorm:create").Register("test:observe-order", observe); err != nil {
		t.Fatal(err)
	}
	ids, err := idgen.New(7)
	if err != nil {
		t.Fatal(err)
	}
	return NewGamePayRepo(&Data{db: db}, log.NewStdLogger(io.Discard), ids).(*gamePayRepo)
}

func TestCreateOrderGeneratesSnowflakeAndPersistsRequestFields(t *testing.T) {
	type requestKey struct{}
	ctx := context.WithValue(context.Background(), requestKey{}, "request-context")
	var inserted []GamePayGame
	repo := newDryRunOrderRepo(t, func(tx *gorm.DB) {
		if tx.Statement.Context.Value(requestKey{}) != "request-context" {
			t.Error("database insert lost the request context")
		}
		if tx.Statement.Table != "tab_user_pay_game_23" {
			t.Errorf("wrong payment shard: %s", tx.Statement.Table)
		}
		inserted = append(inserted, tx.Statement.ReflectValue.Interface().(GamePayGame))
	})
	req := &v1.CreateOrderRequest{
		GameId: 23, UserId: 42, AppId: "test-app", PayAmount: 6.5,
		PayCurrency: "CNY", PaySway: "test", PayIp: "198.51.100.10",
		ReceiptMd5: strings.Repeat("a", 32),
	}
	seen := make(map[string]bool)
	for i := 0; i < 2; i++ {
		order, err := repo.CreateOrder(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(order.PayOrderNumber, "_")
		if len(parts) != 2 || parts[1] != "23" {
			t.Fatalf("order number = %q, want <snowflake>_23", order.PayOrderNumber)
		}
		value, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || value <= 0 || (value>>12)&1023 != 7 || seen[order.PayOrderNumber] {
			t.Fatalf("invalid or duplicate snowflake order number: %q", order.PayOrderNumber)
		}
		seen[order.PayOrderNumber] = true
		if order.PayStatus != 1 || order.UserId != 42 || order.PayAmount != 6.5 {
			t.Fatalf("wrong created order: %+v", order)
		}
	}
	if len(inserted) != 2 {
		t.Fatalf("insert count = %d", len(inserted))
	}
	for _, record := range inserted {
		if record.ReceiptMd5 != req.ReceiptMd5 || record.PayIP != req.PayIp || record.PayStatus != 1 || record.PayGameStatus != 1 {
			t.Fatalf("request fields or initial status not persisted: %+v", record)
		}
	}
}

func TestCreateOrderStopsWhenRequestIsCanceled(t *testing.T) {
	called := false
	repo := newDryRunOrderRepo(t, func(*gorm.DB) { called = true })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := repo.CreateOrder(ctx, &v1.CreateOrderRequest{GameId: 23})
	if !errors.Is(err, context.Canceled) || called {
		t.Fatalf("canceled request reached insert: err=%v called=%v", err, called)
	}
}
