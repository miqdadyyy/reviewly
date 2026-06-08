package jwt

import (
	"context"
	"strconv"

	"github.com/golang-jwt/jwt"
)

func ClaimInt64(ctx context.Context, claims jwt.MapClaims, key string) (value int64, err error) {
	switch v := claims[key].(type) {
	case float64:
		return int64(v), nil
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, err
		}
		return parsed, nil
	default:
		return 0, err
	}
}
