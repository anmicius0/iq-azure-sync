package app

import (
	"context"
	"testing"

	"github.com/anmicius0/iq-azure-sync/internal/config"
	"github.com/anmicius0/iq-azure-sync/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAzureClient is a mock implementation of AzureClient
type MockAzureClient struct {
	mock.Mock
}

func (m *MockAzureClient) GetProjects() ([]models.AzureProject, error) {
	args := m.Called()
	return args.Get(0).([]models.AzureProject), args.Error(1)
}

func (m *MockAzureClient) GetRepoURL(projectID, repoName string) (string, error) {
	args := m.Called(projectID, repoName)
	return args.String(0), args.Error(1)
}

// MockIQClient is a mock implementation of IQClient
type MockIQClient struct {
	mock.Mock
}

func (m *MockIQClient) GetApplications(orgID string) ([]models.IQApplication, error) {
	args := m.Called(orgID)
	return args.Get(0).([]models.IQApplication), args.Error(1)
}

func (m *MockIQClient) CreateApplication(name, repoURL, branch, orgID string) (string, error) {
	args := m.Called(name, repoURL, branch, orgID)
	return args.String(0), args.Error(1)
}

func (m *MockIQClient) SetSourceControl(appID, repoURL, branch string) error {
	args := m.Called(appID, repoURL, branch)
	return args.Error(0)
}

func (m *MockIQClient) ScanApplication(appID, stageID, branchName string) error {
	args := m.Called(appID, stageID, branchName)
	return args.Error(0)
}

func TestSyncer_Run(t *testing.T) {
	// Setup
	cfg := &config.Config{
		Organizations: map[string]string{
			"Test Org": "org-id-1",
		},
		ProjectDescTemplate: "權責部門：{}",
		DefaultBranch:       "master",
		StageID:             "source",
	}

	mockAzure := new(MockAzureClient)
	mockIQ := new(MockIQClient)
	syncer := NewSyncer(cfg, mockAzure, mockIQ)

	// Test Data
	azureProjects := []models.AzureProject{
		{ID: "p1", Name: "Project1", Description: "權責部門：Test Org"},
		{ID: "p2", Name: "Project2", Description: "Other Org"},
	}

	// Expectations
	mockAzure.On("GetProjects").Return(azureProjects, nil)

	// For "Test Org"
	mockIQ.On("GetApplications", "org-id-1").Return([]models.IQApplication{}, nil) // No existing apps

	// Project1 should be created and scanned
	mockAzure.On("GetRepoURL", "p1", "Project1").Return("http://repo.url", nil)
	mockIQ.On("CreateApplication", "Project1", "http://repo.url", "master", "org-id-1").Return("app-id-1", nil)
	mockIQ.On("SetSourceControl", "app-id-1", "http://repo.url", "master").Return(nil)
	mockIQ.On("ScanApplication", "app-id-1", "source", "master").Return(nil)

	// Execute
	err := syncer.Run(context.Background())

	// Verify
	assert.NoError(t, err)
	mockAzure.AssertExpectations(t)
	mockIQ.AssertExpectations(t)
}

func TestSyncer_Run_ExistingApp(t *testing.T) {
	// Setup
	cfg := &config.Config{
		Organizations: map[string]string{
			"Test Org": "org-id-1",
		},
		ProjectDescTemplate: "權責部門：{}",
		DefaultBranch:       "master",
		StageID:             "source",
	}

	mockAzure := new(MockAzureClient)
	mockIQ := new(MockIQClient)
	syncer := NewSyncer(cfg, mockAzure, mockIQ)

	// Test Data
	azureProjects := []models.AzureProject{
		{ID: "p1", Name: "Project1", Description: "權責部門：Test Org"},
	}
	iqApps := []models.IQApplication{
		{ID: "app-id-1", Name: "Project1"},
	}

	// Expectations
	mockAzure.On("GetProjects").Return(azureProjects, nil)

	// For "Test Org"
	mockIQ.On("GetApplications", "org-id-1").Return(iqApps, nil) // App exists

	// Project1 should ONLY be scanned (no creation)
	mockIQ.On("ScanApplication", "app-id-1", "source", "master").Return(nil)

	// Execute
	err := syncer.Run(context.Background())

	// Verify
	assert.NoError(t, err)
	mockAzure.AssertExpectations(t)
	mockIQ.AssertExpectations(t)
}
