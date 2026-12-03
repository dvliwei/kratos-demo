package data

import (
	"context"
	"strings"

	"gameuser-service/internal/biz"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

func NewGameUserLoginRepo(d *Data, logger log.Logger) biz.GameUserLoginRepo {
	return &gameUserRepo{db: d.db, log: log.NewHelper(logger)}
}

func (r *gameUserRepo) FindForLogin(ctx context.Context, account string, userID *int64) (*biz.GameUser, error) {
	s := biz.Search{Account: account, UserID: userID}
	where, params := searchPredicate(s, 0)
	parts := []string{}
	args := []any{}
	const columns = "user_id,account,password,lock_status,nick_name"
	for _, table := range searchTables(s) {
		parts = append(parts, "SELECT "+columns+" FROM "+table+" WHERE "+where)
		args = append(args, params...)
	}
	var matches []GameUserModel
	query := "SELECT * FROM (" + strings.Join(parts, " UNION ALL ") + ") AS players LIMIT 2"
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&matches).Error; err != nil {
		return nil, r.dbError(err)
	}
	if len(matches) != 1 {
		return nil, errors.Unauthorized("GAME_USER_INVALID_CREDENTIALS", "invalid or ambiguous account; provide user_id when needed")
	}
	u := matches[0].toBiz()
	u.Password = matches[0].Password
	return u, nil
}
func (r *gameUserRepo) SaveLoginToken(ctx context.Context, u *biz.GameUser, token string) error {
	table, err := userTable(u.UserID)
	if err != nil {
		return err
	}
	// Conditional write prevents a lock, deletion or credential change during login.
	result := r.db.WithContext(ctx).Table(table).Model(&GameUserModel{}).
		Where("user_id = ? AND BINARY password = ? AND lock_status = 0", u.UserID, u.Password).
		Update("token", token)
	if result.Error != nil {
		return r.dbError(result.Error)
	}
	if result.RowsAffected != 1 {
		return errors.Unauthorized("GAME_USER_SESSION_CHANGED", "player credentials or status changed; login again")
	}
	return nil
}
