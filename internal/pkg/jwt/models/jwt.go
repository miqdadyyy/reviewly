package models

import (
	"github.com/golang-jwt/jwt"
	"gopkg.in/guregu/null.v4"
)

type (
	VerifyGithubAppStatePayload struct {
		Purpose string `json:"purpose"`
		State   string `json:"state"`
	}

	VerifyGithubAppStateResult struct {
		ID int64 `json:"id"`
	}

	SignGithubAppStatePayload struct {
		Purpose          string      `json:"purpose"`
		ID               null.Int    `json:"id"`
		Organization     null.Bool   `json:"organization"`
		OrganizationName null.String `json:"organization_name"`
	}

	GithubAppStateClaims struct {
		jwt.MapClaims
		Purpose          string      `json:"purpose"`
		Nonce            string      `json:"nonce"`
		ExpiredAt        int64       `json:"exp"`
		ID               null.Int    `json:"id,omitempty"`
		Organization     null.Bool   `json:"organization,omitempty"`
		OrganizationName null.String `json:"organization_name,omitempty"`
	}
)
