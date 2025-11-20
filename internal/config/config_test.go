package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadOrganizations(t *testing.T) {
	tests := []struct {
		name        string
		jsonContent string
		wantErr     bool
		errMsg      string
	}{
		{
			name:        "Valid JSON",
			jsonContent: `{"Org1": "ID1", "Org2": "ID2"}`,
			wantErr:     false,
		},
		{
			name:        "Empty Key",
			jsonContent: `{"": "ID1"}`,
			wantErr:     true,
			errMsg:      "organization entry has empty key or value",
		},
		{
			name:        "Empty Value",
			jsonContent: `{"Org1": ""}`,
			wantErr:     true,
			errMsg:      "organization entry has empty key or value",
		},
		{
			name:        "Invalid JSON",
			jsonContent: `{"Org1": "ID1",}`,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a temporary file
			tmpfile, err := os.CreateTemp("", "organizations.*.json")
			require.NoError(t, err)
			defer os.Remove(tmpfile.Name())

			// Write content to the file
			if _, err := tmpfile.Write([]byte(tt.jsonContent)); err != nil {
				t.Fatal(err)
			}
			if err := tmpfile.Close(); err != nil {
				t.Fatal(err)
			}

			// Test loadOrganizations
			orgs, err := loadOrganizations(tmpfile.Name())

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, orgs)
			}
		})
	}
}

func TestValidateRequired(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "All fields present",
			config: Config{
				AzureDevOpsToken: "token",
				AzureDevOpsOrg:   "org",
				IQServerURL:      "url",
				IQUsername:       "user",
				IQPassword:       "pass",
			},
			wantErr: false,
		},
		{
			name: "Missing Token",
			config: Config{
				AzureDevOpsOrg: "org",
				IQServerURL:    "url",
				IQUsername:     "user",
				IQPassword:     "pass",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRequired(tt.config)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
