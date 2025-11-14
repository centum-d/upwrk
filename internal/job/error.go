package job

import "errors"

var (
	ErrJobNotFound = errors.New("the job was not found in the repository")
	ErrUpdateJob   = errors.New("failed to update the job in the repository")
)
