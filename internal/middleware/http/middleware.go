package http

import (
	"github.com/Aincrads/go-project-template/internal/pkg/jwt"
)

type HttpMiddleware struct {
	jwtClient jwt.IJWTClient
}

func NewHttpMiddleware(
	jwtClient jwt.IJWTClient,
) *HttpMiddleware {
	return &HttpMiddleware{
		jwtClient: jwtClient,
	}
}
