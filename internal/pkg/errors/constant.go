package errors

import "errors"

var (
	ErrConsumerGroupRequired   = errors.New("consumer group is required")
	ErrOAuthProviderFailed     = errors.New("oauth provider returned error")
	ErrInvalidOAuthState       = errors.New("invalid oauth state")
	ErrInvalidOAuthClaims      = errors.New("invalid oauth state claims")
	ErrProviderNotFound        = errors.New("provider not found")
	ErrUnsupportedProvider     = errors.New("unsupported provider type")
	ErrSignOAuthState          = errors.New("failed to sign oauth state")
	ErrProviderMetadataIsEmpty = errors.New("provider metadata is empty")
	ErrConnectedRepoNotFound   = errors.New("connected repo not found")
	ErrPullRequestNotFound     = errors.New("pull request not found")
)
