// main.go
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/anmicius0/iq-azure-sync/internal/api"
	"github.com/anmicius0/iq-azure-sync/internal/app"
	"github.com/anmicius0/iq-azure-sync/internal/config"
	"go.uber.org/zap"
)

func main() {
	// Initialize logging and config first
	cfg, err := config.LoadConfig()
	if err != nil {
		// We can't use the configured logger yet, so use a basic one or panic
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}
	app.InitLogging(cfg.LogLevel)

	// Use the flag package to handle the -h/--help flags automatically
	flag.Parse()

	logger := zap.L()
	logger.Info("starting application", zap.Int("org_count", len(cfg.Organizations)))

	// Create a background context for the application
	ctx := context.Background()

	// Initialize API clients
	logger.Debug("init azure client")
	azureClient, err := api.NewAzureDevOpsClient(cfg)
	if err != nil {
		logger.Fatal("Failed to create Azure DevOps client", zap.Error(err))
	}

	logger.Debug("init IQ client")
	iqClient, err := api.NewIQServerClient(cfg)
	if err != nil {
		logger.Fatal("Failed to create IQ Server client", zap.Error(err))
	}

	// Initialize and run the syncer
	logger.Info("starting synchronization process")
	syncer := app.NewSyncer(cfg, azureClient, iqClient)
	err = syncer.Run(ctx)
	if err != nil {
		logger.Error("synchronization completed with errors", zap.Error(err))
		os.Exit(1)
	}
	logger.Info("synchronization completed successfully")
}
