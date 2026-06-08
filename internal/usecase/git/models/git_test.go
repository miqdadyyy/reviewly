package models

import (
	"testing"

	appvalidator "github.com/miqdadyyy/reviewly/internal/pkg/validator"
	"github.com/stretchr/testify/assert"
)

func TestProcessGithubAppInstallRequestValidation(t *testing.T) {
	validator := appvalidator.NewValidator()

	tests := []struct {
		name    string
		req     ProcessGithubAppInstallRequest
		wantErr bool
	}{
		{
			name: "valid install callback accepts jwt state",
			req: ProcessGithubAppInstallRequest{
				InstallationID: "12345",
				SetupAction:    "install",
				State:          "eyJhbGciOiJIUzI1NiJ9.payload.signature",
			},
		},
		{
			name: "valid update callback accepts jwt state",
			req: ProcessGithubAppInstallRequest{
				InstallationID: "12345",
				SetupAction:    "update",
				State:          "eyJhbGciOiJIUzI1NiJ9.payload.signature",
			},
		},
		{
			name: "invalid setup action fails",
			req: ProcessGithubAppInstallRequest{
				InstallationID: "12345",
				SetupAction:    "delete",
				State:          "eyJhbGciOiJIUzI1NiJ9.payload.signature",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := validator.ValidateStruct(tt.req)

			if tt.wantErr {
				assert.NotEmpty(t, errs)
				return
			}
			assert.Empty(t, errs)
		})
	}
}
