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

	ErrConnectorNotFound       = errors.New("ai connector not found")
	ErrUnsupportedLLMProvider  = errors.New("unsupported llm provider type")
	ErrLLMRequestFailed        = errors.New("llm request failed")
	ErrLLMEmptyResponse        = errors.New("llm returned an empty response")
	ErrLLMNoModelsAvailable    = errors.New("no models returned by provider")
	ErrReviewParseFailed       = errors.New("failed to parse llm review response")
	ErrRepositoryNotFound      = errors.New("connected git not found")
	ErrInvalidRepoStatus       = errors.New("invalid git status")
	ErrPullRequestNotFound     = errors.New("pull request not found")
	ErrUnsupportedReviewMethod = errors.New("unsupported review method")
	ErrRepositoryRuleEmpty     = errors.New("repository rule content is empty")

	ErrUnsupportedProviderOperation = errors.New("provider operation is not supported")

	ErrAIConnectorNotConfigured = errors.New("connected git has no ai connector configured")
	ErrPRReviewNotFound         = errors.New("pr review not found")
	ErrRetryTokenInvalid        = errors.New("retry token is invalid or already used")
	ErrUnsupportedWebhookEvent  = errors.New("webhook event type is not supported")

	ErrEventNotHandled    = errors.New("event not handled")
	ErrRepositoryInactive = errors.New("reviews are disabled for this repository")
)
