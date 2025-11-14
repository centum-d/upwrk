package feed

import "errors"

var (
	ErrFeedNotFound = errors.New("the feed was not found in the repository")
	ErrCreateFeed   = errors.New("failed to add the feed to the repository")
	ErrUpdateFeed   = errors.New("failed to update the feed in the repository")
)
