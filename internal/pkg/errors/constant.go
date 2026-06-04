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

	ErrConnectorNotFound      = errors.New("ai connector not found")
	ErrUnsupportedLLMProvider = errors.New("unsupported llm provider type")
	ErrLLMRequestFailed       = errors.New("llm request failed")
	ErrLLMEmptyResponse       = errors.New("llm returned an empty response")
	ErrLLMNoModelsAvailable   = errors.New("no models returned by provider")
	ErrReviewParseFailed      = errors.New("failed to parse llm review response")
	ErrConnectedRepoNotFound  = errors.New("connected repo not found")
	ErrInvalidRepoStatus      = errors.New("invalid repo status")
	ErrPullRequestNotFound    = errors.New("pull request not found")
)
