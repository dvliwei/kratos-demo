package data

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gameuser-service/internal/biz"
	"gameuser-service/internal/conf"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	mysqldriver "github.com/go-sql-driver/mysql"
)

// The DSN must allow creating an isolated database. Never uses an existing schema.
func TestMySQLPlayerLifecycle(t *testing.T) {
	dsn := os.Getenv("GAMEUSER_TEST_DSN")
	if dsn == "" {
		t.Skip("set GAMEUSER_TEST_DSN to run isolated MySQL integration")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = ""
	cfg.ParseTime = true
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	dbName := fmt.Sprintf("gameuser_test_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE `"+dbName+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		t.Fatal(err)
	}
	t.Logf("isolated database: %s", dbName)
	defer func() {
		if _, err := admin.Exec("DROP DATABASE `" + dbName + "`"); err != nil {
			t.Error(err)
		}
	}()
	cfg.DBName = dbName
	cfg.ParseTime = false // NewData normalizes datetime handling and connection timeouts.
	database, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "mysql", Source: cfg.FormatDSN()}})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	db := database.db
	schema, err := os.ReadFile("../../sql/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range strings.Split(string(schema), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if err := db.WithContext(ctx).Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	r := NewGameUserRepo(&Data{db: db}, log.NewStdLogger(os.Stderr))
	for _, id := range []int64{100, 101, 102, 199, 200, 201} {
		u := &biz.GameUser{UserID: id, Account: fmt.Sprintf("g%d", id), Password: strings.Repeat("a", 32), NickName: "玩家", FGameID: 9, LockStatus: 1}
		if err := r.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	u, err := r.Get(ctx, 101)
	if err != nil || u.UserID != 101 || u.ID == 0 || u.Password != "" || u.CreatedAt == nil {
		t.Fatalf("get: %+v %v", u, err)
	}
	if err := r.Create(ctx, &biz.GameUser{UserID: 101, Account: "duplicate", Password: "opaque"}); errors.Code(err) != 409 {
		t.Fatalf("duplicate: %v", err)
	}
	u, err = r.Update(ctx, 101, map[string]any{"lock_status": int32(0), "nick_name": ""})
	if err != nil || u.LockStatus != 0 || u.NickName != "" {
		t.Fatalf("zero update: %+v %v", u, err)
	}
	if _, err := r.Update(ctx, 101, map[string]any{"lock_status": int32(0)}); err != nil {
		t.Fatalf("unchanged update: %v", err)
	}
	rows, err := r.List(ctx, biz.ListQuery{Size: 3})
	if err != nil || len(rows) != 3 || rows[0].UserID != 201 || rows[2].UserID != 199 {
		t.Fatalf("first page: %+v %v", rows, err)
	}
	rows, err = r.List(ctx, biz.ListQuery{Size: 3, BeforeID: 199})
	if err != nil || len(rows) != 3 || rows[0].UserID != 102 || rows[2].UserID != 100 {
		t.Fatalf("next page: %+v %v", rows, err)
	}
	zero := int32(0)
	count, err := r.Count(ctx, biz.Search{LockStatus: &zero})
	if err != nil || count != 1 {
		t.Fatalf("zero filter: %d %v", count, err)
	}
	if err := r.Delete(ctx, 101); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, 101); errors.Code(err) != 404 {
		t.Fatalf("deleted get: %v", err)
	}
	if _, err := r.Update(ctx, 101, map[string]any{"nick_name": "deleted"}); errors.Code(err) != 404 {
		t.Fatalf("deleted update: %v", err)
	}
	if err := r.Delete(ctx, 101); errors.Code(err) != 404 {
		t.Fatalf("deleted delete: %v", err)
	}
	count, err = r.Count(ctx, biz.Search{})
	if err != nil || count != 5 {
		t.Fatalf("active count: %d %v", count, err)
	}
	var physicalCount int64
	if err := db.Raw("SELECT COUNT(*) FROM tab_user_1 WHERE user_id = 101 AND deleted_at IS NOT NULL").Scan(&physicalCount).Error; err != nil || physicalCount != 1 {
		t.Fatalf("physical row: %d %v", physicalCount, err)
	}
	// Reserved table 100 must never leak into normal queries or totals.
	if err := db.Exec("INSERT INTO tab_user_100 (user_id,account,password) VALUES (999,'reserved','opaque')").Error; err != nil {
		t.Fatal(err)
	}
	count, err = r.Count(ctx, biz.Search{})
	if err != nil || count != 5 {
		t.Fatalf("reserved table included: %d %v", count, err)
	}
	// Corrupt/missing shards must cause an error, never a misleading partial result.
	if err := db.Exec("DROP TABLE tab_user_88").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := r.Count(ctx, biz.Search{}); err == nil {
		t.Fatal("missing shard was ignored")
	}
	id := int64(102)
	if count, err := r.Count(ctx, biz.Search{UserID: &id}); err != nil || count != 1 {
		t.Fatalf("point query touched unrelated shard: %d %v", count, err)
	}
}
