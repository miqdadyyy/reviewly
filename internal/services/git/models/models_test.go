package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gopkg.in/guregu/null.v4"
)

func TestAccessTokenIsExpired(t *testing.T) {
	tests := []struct {
		name  string
		token AccessToken
		want  bool
	}{
		{name: "no expiry never expires", token: AccessToken{Token: "token"}},
		{
			name:  "future expiry not expired",
			token: AccessToken{Token: "token", ExpiresAt: null.TimeFrom(time.Now().Add(time.Hour))},
		},
		{
			name: "past expiry is expired",
			token: AccessToken{
				Token:     "token",
				ExpiresAt: null.TimeFrom(time.Now().Add(-time.Hour)),
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.token.IsExpired())
		})
	}
}
