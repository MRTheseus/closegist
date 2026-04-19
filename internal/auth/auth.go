package auth

import (
	passwordpkg "github.com/thomiceli/opengist/internal/auth/password"
	"github.com/thomiceli/opengist/internal/db"
)

func VerifyPassword(user *db.User, password string) bool {
	ok, _ := passwordpkg.VerifyPassword(user.Password, password)
	return ok
}

func HashPassword(password string) (string, error) {
	return passwordpkg.HashPassword(password)
}
