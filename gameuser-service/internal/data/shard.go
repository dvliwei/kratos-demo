package data

import (
	"fmt"
	"github.com/go-kratos/kratos/v2/errors"
)

func userTable(userID int64) (string, error) {
	if userID <= 0 {
		return "", errors.BadRequest("USER_ID_INVALID", "user_id must be positive")
	}
	return fmt.Sprintf("tab_user_%d", userID%100), nil
}
