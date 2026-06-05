package jwt

import (
	"context"
	"sync"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	jwtpkgm "github.com/miqdadyyy/reviewly/internal/pkg/jwt/models"
	"github.com/miqdadyyy/reviewly/internal/pkg/str"
)

type JWTClient struct {
	cfg         config.JWTConfig
	stateMutex  sync.Mutex
	stateNonces map[string]time.Time
}

func (c *JWTClient) issueStateNonce(expiresAt time.Time) string {
	nonce := str.RandomString(32)
	c.stateMutex.Lock()
	defer c.stateMutex.Unlock()
	if c.stateNonces == nil {
		c.stateNonces = make(map[string]time.Time)
	}
	now := time.Now()
	for key, exp := range c.stateNonces {
		if now.After(exp) {
			delete(c.stateNonces, key)
		}
	}
	c.stateNonces[nonce] = expiresAt
	return nonce
}

func (c *JWTClient) consumeStateNonce(nonce string) bool {
	c.stateMutex.Lock()
	defer c.stateMutex.Unlock()
	expiresAt, ok := c.stateNonces[nonce]
	if !ok {
		return false
	}
	delete(c.stateNonces, nonce)
	return expiresAt.After(time.Now())
}

func (c *JWTClient) SignGithubAppState(
	ctx context.Context,
	payload jwtpkgm.SignGithubAppStatePayload,
) (token string, err error) {
	expiredAt := time.Now().Add(constant.GitOAuthStateTTL)
	nonce := c.issueStateNonce(expiredAt)
	claims := jwtpkgm.GithubAppStateClaims{
		Purpose:          payload.Purpose,
		Nonce:            nonce,
		ExpiredAt:        expiredAt.Unix(),
		ID:               payload.ID,
		Organization:     payload.Organization,
		OrganizationName: payload.OrganizationName,
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(c.cfg.SecretKey))
	if err != nil {
		c.consumeStateNonce(nonce)
		return "", err
	}

	return signed, nil
}

func (c *JWTClient) VerifyGithubAppState(
	ctx context.Context,
	payload jwtpkgm.VerifyGithubAppStatePayload,
) (claims jwtpkgm.GithubAppStateClaims, err error) {
	token, err := jwt.Parse(payload.State, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.ErrInvalidOAuthState
		}
		return []byte(c.cfg.SecretKey), nil
	})
	if err != nil || !token.Valid {
		return claims, errors.ErrInvalidOAuthState
	}

	claims, ok := token.Claims.(jwtpkgm.GithubAppStateClaims)
	if !ok {
		return claims, errors.ErrInvalidOAuthClaims
	}

	if claims.Purpose != payload.Purpose {
		return claims, errors.ErrInvalidOAuthState
	}

	nonce := claims.Nonce
	if nonce == "" || !c.consumeStateNonce(nonce) {
		return claims, errors.ErrInvalidOAuthState
	}

	return claims, nil
}

func NewJWTClient(cfg config.JWTConfig) IJWTClient {
	return &JWTClient{
		cfg: cfg,
	}
}
