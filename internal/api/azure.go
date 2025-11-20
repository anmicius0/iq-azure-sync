// internal/api/azure.go
package api

import (
	"fmt"

	"github.com/anmicius0/iq-azure-sync/internal/config"
	"github.com/anmicius0/iq-azure-sync/internal/models"
	"go.uber.org/zap"
	"resty.dev/v3"
)

type AzureDevOpsClient struct {
	client *resty.Client
	orgURL string
	token  string
}

func NewAzureDevOpsClient(cfg *config.Config) (*AzureDevOpsClient, error) {
	orgURL := fmt.Sprintf("https://dev.azure.com/%s", cfg.AzureDevOpsOrg)

	client := newRestClient(cfg)

	return &AzureDevOpsClient{
		client: client,
		orgURL: orgURL,
		token:  cfg.AzureDevOpsToken,
	}, nil
}

func (c *AzureDevOpsClient) GetProjects() ([]models.AzureProject, error) {
	logger := zap.L().Named("azure-client")
	url := fmt.Sprintf("%s/_apis/projects?api-version=6.0", c.orgURL)
	logger.Debug("get projects", zap.String("url", url))

	var response struct {
		Value []models.AzureProject `json:"value"`
	}

	resp, err := c.client.R().
		SetBasicAuth("", c.token).
		SetResult(&response).
		Get(url)
	if e := logAPIError(logger, err, resp, "get projects", zap.String("url", url)); e != nil {
		return nil, e
	}
	logger.Debug("fetched azure projects", zap.Int("count", len(response.Value)))
	return response.Value, nil
}

func (c *AzureDevOpsClient) GetRepoURL(projectID, repoName string) (string, error) {
	logger := zap.L().Named("azure-client")
	url := fmt.Sprintf("%s/%s/_apis/git/repositories/%s?api-version=6.0", c.orgURL, projectID, repoName)
	logger.Debug("get repo url", zap.String("projectID", projectID), zap.String("repoName", repoName))

	var response models.AzureRepo

	resp, err := c.client.R().
		SetBasicAuth("", c.token).
		SetResult(&response).
		Get(url)
	if e := logAPIError(logger, err, resp, "get repo url", zap.String("projectID", projectID), zap.String("repoName", repoName)); e != nil {
		return "", e
	}
	logger.Debug("retrieved repo url", zap.String("repoURL", response.RemoteURL))
	return response.RemoteURL, nil
}
