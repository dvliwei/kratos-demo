package data

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"
	"time"

	"gameuser-service/internal/biz"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	mysql "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GameUserModel struct {
	ID                       uint32         `gorm:"column:id;primaryKey;autoIncrement"`
	CreatedAt                *time.Time     `gorm:"column:created_at"`
	UpdatedAt                *time.Time     `gorm:"column:updated_at"`
	DeletedAt                gorm.DeletedAt `gorm:"column:deleted_at"`
	UserID                   int64          `gorm:"column:user_id"`
	Account                  string         `gorm:"column:account"`
	Password                 string         `gorm:"column:password"`
	PromotesID               int32          `gorm:"column:promotes_id"`
	PromoteAccount           string         `gorm:"column:promote_account"`
	FGameID                  int32          `gorm:"column:fgame_id"`
	AntiAddiction            int32          `gorm:"column:anti_addiction"`
	LockStatus               int32          `gorm:"column:lock_status"`
	AgeStatus                int32          `gorm:"column:age_status"`
	UserName                 string         `gorm:"column:user_name"`
	UserIdentificationNumber string         `gorm:"column:user_identification_number"`
	FRegisterWay             int32          `gorm:"column:fregister_way"`
	RegisterWay              int32          `gorm:"column:register_way"`
	StatusType               int32          `gorm:"column:status_type"`
	RegisterIP               string         `gorm:"column:register_ip"`
	RegisterTime             int64          `gorm:"column:register_time"`
	Token                    string         `gorm:"column:token"`
	SDKVersion               string         `gorm:"column:sdk_version"`
	NickName                 string         `gorm:"column:nick_name"`
	HeadImg                  string         `gorm:"column:head_img"`
	DebugStatus              int32          `gorm:"column:debug_status"`
	GameDebugStatus          int32          `gorm:"column:game_debug_status"`
	H5PayStatus              int32          `gorm:"column:h5_pay_status"`
	IDCardPI                 string         `gorm:"column:idcard_pi"`
}

// Never select stored credentials for management queries.
const publicColumns = "id,created_at,updated_at,user_id,account,promotes_id,promote_account,fgame_id,anti_addiction,lock_status,age_status,user_name,user_identification_number,fregister_way,register_way,status_type,register_ip,register_time,sdk_version,nick_name,head_img,debug_status,game_debug_status,h5_pay_status,idcard_pi"

type gameUserRepo struct {
	db  *gorm.DB
	log *log.Helper
}

func NewGameUserRepo(d *Data, logger log.Logger) biz.GameUserRepo {
	return &gameUserRepo{db: d.db, log: log.NewHelper(logger)}
}

func (r *gameUserRepo) dbError(err error) error {
	if err == nil {
		return nil
	}
	if stderrors.Is(err, gorm.ErrRecordNotFound) {
		return errors.NotFound("GAME_USER_NOT_FOUND", "player not found")
	}
	if stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var duplicate *mysql.MySQLError
	if stderrors.As(err, &duplicate) && duplicate.Number == 1062 {
		return errors.Conflict("GAME_USER_EXISTS", "player ID or account already exists")
	}
	r.log.Errorf("gameuser database operation failed: %v", err)
	return errors.InternalServer("GAME_USER_DATABASE_ERROR", "player database operation failed")
}
func (r *gameUserRepo) Create(ctx context.Context, u *biz.GameUser) error {
	table, err := userTable(u.UserID)
	if err != nil {
		return err
	}
	m := &GameUserModel{UserID: u.UserID, Account: u.Account, Password: u.Password, PromotesID: u.PromotesID, PromoteAccount: u.PromoteAccount,
		FGameID: u.FGameID, FRegisterWay: u.FRegisterWay, RegisterWay: u.RegisterWay, RegisterIP: u.RegisterIP, RegisterTime: u.RegisterTime,
		SDKVersion: u.SDKVersion, NickName: u.NickName, HeadImg: u.HeadImg, LockStatus: u.LockStatus}
	if err := r.db.WithContext(ctx).Table(table).Create(m).Error; err != nil {
		return r.dbError(err)
	}
	u.ID = m.ID
	u.CreatedAt = m.CreatedAt
	u.UpdatedAt = m.UpdatedAt
	return nil
}
func (r *gameUserRepo) Get(ctx context.Context, id int64) (*biz.GameUser, error) {
	table, err := userTable(id)
	if err != nil {
		return nil, err
	}
	var m GameUserModel
	if err := r.db.WithContext(ctx).Table(table).Select(publicColumns).First(&m, "user_id = ?", id).Error; err != nil {
		return nil, r.dbError(err)
	}
	return m.toBiz(), nil
}

func searchPredicate(s biz.Search, before int64) (string, []any) {
	where := "deleted_at IS NULL"
	args := []any{}
	if s.UserID != nil {
		where += " AND user_id = ?"
		args = append(args, *s.UserID)
	}
	if s.Account != "" {
		where += " AND account = ?"
		args = append(args, s.Account)
	}
	for _, f := range []struct {
		name  string
		value *int32
	}{{"fgame_id", s.FGameID}, {"promotes_id", s.PromotesID}, {"lock_status", s.LockStatus}, {"status_type", s.StatusType}} {
		if f.value != nil {
			where += " AND " + f.name + " = ?"
			args = append(args, *f.value)
		}
	}
	if before > 0 {
		where += " AND user_id < ?"
		args = append(args, before)
	}
	return where, args
}
func searchTables(s biz.Search) []string {
	if s.UserID != nil {
		table, _ := userTable(*s.UserID)
		return []string{table}
	}
	tables := make([]string, 100)
	for i := range tables {
		tables[i] = fmt.Sprintf("tab_user_%d", i)
	}
	return tables
}

func (r *gameUserRepo) List(ctx context.Context, q biz.ListQuery) ([]*biz.GameUser, error) {
	where, params := searchPredicate(q.Search, q.BeforeID)
	tables := searchTables(q.Search)
	parts := make([]string, 0, len(tables))
	args := make([]any, 0, len(tables)*(len(params)+1)+1)
	for _, table := range tables {
		parts = append(parts, "(SELECT "+publicColumns+" FROM "+table+" WHERE "+where+" ORDER BY user_id DESC LIMIT ?)")
		args = append(args, params...)
		args = append(args, q.Size)
	}
	query := "SELECT * FROM (" + strings.Join(parts, " UNION ALL ") + ") AS players ORDER BY user_id DESC LIMIT ?"
	args = append(args, q.Size)
	var rows []GameUserModel
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, r.dbError(err)
	}
	users := make([]*biz.GameUser, 0, len(rows))
	for _, row := range rows {
		users = append(users, row.toBiz())
	}
	return users, nil
}
func (r *gameUserRepo) Count(ctx context.Context, s biz.Search) (int64, error) {
	where, params := searchPredicate(s, 0)
	tables := searchTables(s)
	parts := make([]string, 0, len(tables))
	args := []any{}
	for _, table := range tables {
		parts = append(parts, "SELECT COUNT(*) AS total FROM "+table+" WHERE "+where)
		args = append(args, params...)
	}
	var total int64
	err := r.db.WithContext(ctx).Raw("SELECT COALESCE(SUM(total),0) FROM ("+strings.Join(parts, " UNION ALL ")+") AS shard_counts", args...).Scan(&total).Error
	return total, r.dbError(err)
}
func (r *gameUserRepo) Update(ctx context.Context, id int64, fields map[string]any) (*biz.GameUser, error) {
	table, err := userTable(id)
	if err != nil {
		return nil, err
	}
	var m GameUserModel
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock also distinguishes an unchanged update from a missing/deleted player.
		if err := tx.Table(table).Select(publicColumns).Clauses(clause.Locking{Strength: "UPDATE"}).First(&m, "user_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Table(table).Model(&GameUserModel{}).Where("user_id = ?", id).Updates(fields).Error; err != nil {
			return err
		}
		return tx.Table(table).Select(publicColumns).First(&m, "user_id = ?", id).Error
	})
	if err != nil {
		return nil, r.dbError(err)
	}
	return m.toBiz(), nil
}
func (r *gameUserRepo) Delete(ctx context.Context, id int64) error {
	table, err := userTable(id)
	if err != nil {
		return err
	}
	result := r.db.WithContext(ctx).Table(table).Where("user_id = ?", id).Delete(&GameUserModel{})
	if result.Error != nil {
		return r.dbError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.NotFound("GAME_USER_NOT_FOUND", "player not found")
	}
	return nil
}
func (m GameUserModel) toBiz() *biz.GameUser {
	return &biz.GameUser{ID: m.ID, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt, UserID: m.UserID, Account: m.Account,
		PromotesID: m.PromotesID, PromoteAccount: m.PromoteAccount, FGameID: m.FGameID, AntiAddiction: m.AntiAddiction, LockStatus: m.LockStatus,
		AgeStatus: m.AgeStatus, UserName: m.UserName, UserIdentificationNumber: m.UserIdentificationNumber, FRegisterWay: m.FRegisterWay,
		RegisterWay: m.RegisterWay, StatusType: m.StatusType, RegisterIP: m.RegisterIP, RegisterTime: m.RegisterTime, SDKVersion: m.SDKVersion,
		NickName: m.NickName, HeadImg: m.HeadImg, DebugStatus: m.DebugStatus, GameDebugStatus: m.GameDebugStatus, H5PayStatus: m.H5PayStatus, IDCardPI: m.IDCardPI}
}
