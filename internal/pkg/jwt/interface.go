package jwt

type IJWTClient interface {
	//	SignUserToken(user *authucm.UserClaim, duration ...int64) (*authucm.TokenDetail, error)
	ParseUserToken(tokenString string) (string, error)
	ParseRefreshToken(tokenString string) (string, error)
}
