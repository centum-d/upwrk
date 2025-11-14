package auth

import "errors"

var (
	ErrUserAlreadyTaken        = errors.New("username already taken")
	ErrUserNotFound            = errors.New("user not found")
	ErrWrongUsernameOrPassword = errors.New("wrong username ot password")
	ErrInvalidAccessToken      = errors.New("invalid access token")
)
