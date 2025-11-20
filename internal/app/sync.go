// internal/app/sync.go
package app

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/anmicius0/iq-azure-sync/internal/config"

	"github.com/anmicius0/iq-azure-sync/internal/models"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

// AzureClient defines the interface for Azure DevOps operations
type AzureClient interface {
	GetProjects() ([]models.AzureProject, error)
	GetRepoURL(projectID, repoName string) (string, error)
}

// IQClient defines the interface for IQ Server operations
type IQClient interface {
	GetApplications(orgID string) ([]models.IQApplication, error)
	CreateApplication(name, repoURL, branch, orgID string) (string, error)
	SetSourceControl(appID, repoURL, branch string) error
	ScanApplication(appID, stageID, branchName string) error
}

// Helper function to extract project names for logging
func getProjectNames(projects []models.AzureProject) []string {
	names := make([]string, len(projects))
	for i, p := range projects {
		names[i] = p.Name
	}
	return names
}

// Helper function to extract app names for logging
func getAppNames(apps []models.IQApplication) []string {
	names := make([]string, len(apps))
	for i, a := range apps {
		names[i] = a.Name
	}
	return names
}

type Syncer struct {
	config      *config.Config
	azureClient AzureClient
	iqClient    IQClient
}

func NewSyncer(cfg *config.Config, azure AzureClient, iq IQClient) *Syncer {
	return &Syncer{
		config:      cfg,
		azureClient: azure,
		iqClient:    iq,
	}
}

func (s *Syncer) Run(ctx context.Context) error {
	logger := zap.L().Named("syncer")
	logger.Info("Starting Azure DevOps to Sonatype IQ synchronization")
	logger.Debug("sync configuration", zap.Int("organizationCount", len(s.config.Organizations)))
	startTime := time.Now()

	var totalStats models.SyncStats
	g, ctx := errgroup.WithContext(ctx)

	// Fetch all Azure projects once
	logger.Debug("fetching all azure projects")
	azureProjects, err := s.azureClient.GetProjects()
	if err != nil {
		logger.Error("Failed to fetch Azure projects", zap.Error(err))
		return err
	}
	logger.Info("fetched azure projects", zap.Int("count", len(azureProjects)))
	logger.Debug("azure projects list", zap.Any("projectNames", getProjectNames(azureProjects)))

	for chineseName, orgID := range s.config.Organizations {
		// Capture loop variable for the goroutine
		currentName := chineseName
		currentID := orgID
		logger.Debug("queueing org", zap.String("orgName", currentName), zap.String("orgID", currentID))
		g.Go(func() error {
			stats, err := s.syncOrganization(ctx, currentName, currentID, azureProjects)
			if err != nil {
				logger.Error("Failed to sync organization", zap.String("orgName", currentName), zap.Error(err))
				// Return the error to the errgroup
				return err
			}
			logger.Info("organization sync completed", zap.String("orgName", currentName), zap.Any("stats", stats))
			atomic.AddInt32(&totalStats.Created, int32(stats.Created))
			atomic.AddInt32(&totalStats.Scanned, int32(stats.Scanned))
			atomic.AddInt32(&totalStats.Errors, int32(stats.Errors))
			return nil
		})
	}

	// Wait for all goroutines to finish
	if err := g.Wait(); err != nil {
		logger.Error("Synchronization failed for one or more organizations", zap.Error(err))
		return err
	}

	duration := time.Since(startTime).Round(time.Second)
	logger.Info("Synchronization complete",
		zap.Int32("created", totalStats.Created),
		zap.Int32("scanned", totalStats.Scanned),
		zap.Int32("errors", totalStats.Errors),
		zap.Duration("duration", duration),
	)

	if totalStats.Errors > 0 {
		return fmt.Errorf("%d errors occurred during sync", totalStats.Errors)
	}

	return nil
}

func (s *Syncer) syncOrganization(ctx context.Context, chineseName, orgID string, allProjects []models.AzureProject) (models.SyncStats, error) {
	logger := zap.L().Named("syncer").With(zap.String("org", chineseName), zap.String("orgID", orgID))
	logger.Info("sync organization", zap.String("org", chineseName))

	var stats models.SyncStats

	if chineseName == "" {
		logger.Warn("Skipping organization as 'chineseName' is required for matching.")
		return stats, nil
	}

	// Filter projects for this organization
	searchPattern := strings.Replace(s.config.ProjectDescTemplate, "{}", regexp.QuoteMeta(chineseName), 1)
	logger.Debug("matching projects pattern", zap.String("pattern", searchPattern))
	regex, err := regexp.Compile(searchPattern)
	if err != nil {
		logger.Error("Invalid regex pattern in description template", zap.Error(err), zap.String("pattern", searchPattern))
		return stats, err
	}

	var matchingProjects []models.AzureProject
	for _, p := range allProjects {
		if regex.MatchString(p.Description) {
			logger.Debug("found matching project", zap.String("projectName", p.Name), zap.String("projectID", p.ID))
			matchingProjects = append(matchingProjects, p)
		}
	}

	if len(matchingProjects) == 0 {
		logger.Info("no matching projects for org", zap.Int("checked", len(allProjects)))
		return stats, nil
	}
	logger.Info("discovered matching applications", zap.Int("count", len(matchingProjects)))
	logger.Debug("matching project names", zap.Any("projectNames", getProjectNames(matchingProjects)))

	// Get existing IQ applications for the org
	logger.Debug("fetching existing iq apps")
	iqApps, err := s.iqClient.GetApplications(orgID)
	if err != nil {
		logger.Error("Failed to fetch IQ applications", zap.Error(err))
		return stats, err
	}
	existingApps := make(map[string]string)
	for _, app := range iqApps {
		existingApps[app.Name] = app.ID
	}
	logger.Debug("existing IQ apps", zap.Int("count", len(existingApps)), zap.Any("appNames", getAppNames(iqApps)))

	// Debug logging for Azure applications
	logger.Debug("azure apps for org", zap.Int("totalCount", len(matchingProjects)), zap.Any("azureApplicationNames", getProjectNames(matchingProjects)))

	// Track which apps are new vs existing
	var newApps []string
	var existingOnBoth []string

	for _, project := range matchingProjects {
		_, exists := existingApps[project.Name]
		if exists {
			existingOnBoth = append(existingOnBoth, project.Name)
		}
	}

	for _, project := range matchingProjects {
		// Check for context cancellation
		if err := ctx.Err(); err != nil {
			return stats, err
		}

		created, scanned, errors := s.processProject(project, orgID, existingApps)
		stats.Created += created
		stats.Scanned += scanned
		stats.Errors += errors
		if created > 0 {
			newApps = append(newApps, project.Name)
		}
	}

	// Summary logs
	logger.Info("sync summary", zap.Int("created", len(newApps)), zap.Int("existingBoth", len(existingOnBoth)))

	logger.Info("finished sync for organization", zap.Any("stats", stats))
	return stats, nil
}

func (s *Syncer) processProject(project models.AzureProject, orgID string, existingApps map[string]string) (created, scanned, errors int32) {
	logger := zap.L().Named("syncer").With(zap.String("project", project.Name))
	logger.Debug("process project", zap.String("projectID", project.ID))

	// Check if application already exists in IQ
	appID, exists := existingApps[project.Name]
	if !exists {
		logger.Info("creating IQ application", zap.String("projectName", project.Name))
		logger.Debug("get repo URL", zap.String("projectID", project.ID))
		repoURL, err := s.azureClient.GetRepoURL(project.ID, project.Name)
		if err != nil {
			logger.Error("get repo url failed", zap.Error(err))
			return 0, 0, 1
		}
		logger.Debug("repo url retrieved", zap.String("repoURL", repoURL))
		newAppID, err := s.iqClient.CreateApplication(project.Name, repoURL, s.config.DefaultBranch, orgID)
		if err != nil {
			logger.Error("create application failed", zap.Error(err))
			return 0, 0, 1
		}
		logger.Debug("set source control", zap.String("appID", newAppID), zap.String("branch", s.config.DefaultBranch))
		err = s.iqClient.SetSourceControl(newAppID, repoURL, s.config.DefaultBranch)
		if err != nil {
			logger.Error("set source control failed", zap.Error(err))
			return 0, 0, 1
		}

		appID = newAppID
		created = 1
		logger.Info("created IQ application", zap.String("appID", appID))
	} else {
		logger.Debug("application exists", zap.String("appID", appID))
	}

	// Trigger scan
	logger.Info("initiating scan", zap.String("appID", appID), zap.String("stage", s.config.StageID))
	if err := s.iqClient.ScanApplication(appID, s.config.StageID, s.config.DefaultBranch); err != nil {
		logger.Error("scan initiation failed", zap.Error(err))
		return created, 0, 1
	}
	logger.Debug("scan initiated", zap.String("appID", appID))

	return created, 1, 0
}
