// internal/app/config.go
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	AzureDevOpsToken      string `mapstructure:"AZURE_DEVOPS_TOKEN"`
	AzureDevOpsOrg        string `mapstructure:"AZURE_DEVOPS_ORGANIZATION"`
	IQServerURL           string `mapstructure:"IQ_SERVER_URL"`
	IQUsername            string `mapstructure:"IQ_USERNAME"`
	IQPassword            string `mapstructure:"IQ_PASSWORD"`
	DefaultBranch         string `mapstructure:"DEFAULT_BRANCH"`
	StageID               string `mapstructure:"STAGE_ID"`
	VerifySSL             bool   `mapstructure:"VERIFY_SSL"`
	LogLevel              string `mapstructure:"LOG_LEVEL"`
	ProjectDescTemplate   string `mapstructure:"AZURE_PROJECT_DESCRIPTION_TEMPLATE"`
	Organizations         map[string]string
	OrganizationsFilePath string
}

// LoadConfig reads configuration from .env, environment variables, and the JSON file.
func LoadConfig() (*Config, error) {
	logger := zap.L().Named("config")

	// Load .env file first
	if err := godotenv.Load("config/.env"); err != nil {
		logger.Warn("No .env file found, relying on environment variables", zap.String("path", "config/.env"))
	}

	// Use Viper for environment variables and defaults
	v := viper.New()
	v.AutomaticEnv()
	v.SetDefault("DEFAULT_BRANCH", "master")
	v.SetDefault("STAGE_ID", "source")
	v.SetDefault("LOG_LEVEL", "INFO")
	v.SetDefault("VERIFY_SSL", false)
	v.SetDefault("AZURE_PROJECT_DESCRIPTION_TEMPLATE", "權責部門：{}")
	v.SetDefault("ORGANIZATIONS_FILE_PATH", "config/organizations.json")

	// Bind environment variables to struct fields
	v.BindEnv("AZURE_DEVOPS_TOKEN")
	v.BindEnv("AZURE_DEVOPS_ORGANIZATION")
	v.BindEnv("IQ_SERVER_URL")
	v.BindEnv("IQ_USERNAME")
	v.BindEnv("IQ_PASSWORD")

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal configuration: %w", err)
	}

	// Normalize values and trim whitespace
	cfg.LogLevel = strings.ToUpper(strings.TrimSpace(cfg.LogLevel))
	cfg.AzureDevOpsToken = strings.TrimSpace(cfg.AzureDevOpsToken)
	cfg.AzureDevOpsOrg = strings.TrimSpace(cfg.AzureDevOpsOrg)
	cfg.IQServerURL = strings.TrimSpace(cfg.IQServerURL)

	// Load organizations from JSON file
	orgs, err := loadOrganizations(v.GetString("ORGANIZATIONS_FILE_PATH"))
	if err != nil {
		return nil, fmt.Errorf("failed to load organizations JSON: %w", err)
	}
	cfg.Organizations = orgs
	cfg.OrganizationsFilePath = v.GetString("ORGANIZATIONS_FILE_PATH")

	// Ensure required fields are not empty
	if err := validateRequired(cfg); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Clean up URL trailing slash
	cfg.IQServerURL = strings.TrimRight(cfg.IQServerURL, "/")

	logger.Info("configuration loaded")
	return &cfg, nil
}

func loadOrganizations(path string) (map[string]string, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var orgs map[string]string
	if err := json.Unmarshal(file, &orgs); err != nil {
		return nil, err
	}

	for name, id := range orgs {
		if name == "" || id == "" {
			return nil, fmt.Errorf("organization entry has empty key or value (key: %q, value: %q)", name, id)
		}
	}

	return orgs, nil
}

func validateRequired(cfg Config) error {
	required := map[string]string{
		"Azure DevOps Token": cfg.AzureDevOpsToken,
		"Azure DevOps Org":   cfg.AzureDevOpsOrg,
		"IQ Server URL":      cfg.IQServerURL,
		"IQ Username":        cfg.IQUsername,
		"IQ Password":        cfg.IQPassword,
	}
	for name, value := range required {
		if value == "" {
			return fmt.Errorf("missing required configuration value: %s", name)
		}
	}
	return nil
}
