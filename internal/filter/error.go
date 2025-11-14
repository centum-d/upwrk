package filter

import "errors"

var (
	ErrFilterNotFound = errors.New("the filter was not found in the repository")
	ErrCreateFilter   = errors.New("failed to add the filter to the repository")
	ErrUpdateFilter   = errors.New("failed to update the filter in the repository")
)
