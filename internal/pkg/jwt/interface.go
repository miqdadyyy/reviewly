package jwt

import (
	"context"

	jwtpkgm "github.com/miqdadyyy/reviewly/internal/pkg/jwt/models"
)

type IJWTClient interface {
	SignGithubAppState(
		ctx context.Context,
		payload jwtpkgm.SignGithubAppStatePayload,
	) (token string, err error)
	VerifyGithubAppState(
		ctx context.Context,
		payload jwtpkgm.VerifyGithubAppStatePayload,
	) (claim jwtpkgm.GithubAppStateClaims, err error)
}
