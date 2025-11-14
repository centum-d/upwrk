package user

import "errors"

var (
	ErrUserNotFound    = errors.New("the User was not found in the repository")
	ErrFailedToAddUser = errors.New("failed to add the User to the repository")
	ErrUpdateUser      = errors.New("failed to update the User in the repository")
)
