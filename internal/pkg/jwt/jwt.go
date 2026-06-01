package jwt

import (
	"errors"

	"github.com/golang-jwt/jwt"

	"github.com/Aincrads/go-project-template/internal/pkg/config"
)

type JWTClient struct {
	cfg config.JWTConfig
}

func NewJWTClient(cfg config.JWTConfig) IJWTClient {
	return &JWTClient{
		cfg: cfg,
	}
}

//func (u *JWTClient) SignUserToken(
//	user *authucm.UserClaim,
//	duration ...int64,
//) (*authucm.TokenDetail, error) {
//	expiredDuration := u.cfg.ExpirationInSeconds
//	if len(duration) > 0 {
//		expiredDuration = int64(duration[0])
//	}
//
//	accessTokenExpiredAt := time.Now().Add(time.Second * time.Duration(expiredDuration))
//	accessTokenClaim := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
//		"sub":   user.ID,
//		"name":  user.Name,
//		"email": user.Email,
//		"exp":   accessTokenExpiredAt.Unix(),
//	})
//
//	accessToken, err := accessTokenClaim.SignedString([]byte(u.cfg.SecretKey))
//	if err != nil {
//		return nil, err
//	}
//
//	refreshTokenClaim := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
//		"sub":  user.ID,
//		"type": "refresh",
//		"exp": time.Now().
//			Add(time.Hour * 24 * 30).
//			Unix(),
//	})
//
//	refreshToken, err := refreshTokenClaim.SignedString([]byte(u.cfg.RefreshSecretKey))
//	if err != nil {
//		return nil, err
//	}
//
//	return &authucm.TokenDetail{
//		AccessToken:  accessToken,
//		RefreshToken: refreshToken,
//		ExpiredIn:    expiredDuration,
//		ExpiredAt:    accessTokenExpiredAt.Format(time.RFC3339),
//	}, nil
//}

func (u *JWTClient) ParseUserToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(u.cfg.SecretKey), nil
	})

	if err != nil {
		return "", err
	}

	if !token.Valid {
		return "", errors.New("token expired")
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		return claims["sub"].(string), nil
	}

	return "", errors.New("failed to parse token")
}

func (u *JWTClient) ParseRefreshToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(u.cfg.RefreshSecretKey), nil
	})

	if err != nil {
		return "", err
	}

	if !token.Valid {
		return "", errors.New("token expired")
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		return claims["sub"].(string), nil
	}

	return "", errors.New("failed to parse token")
}
