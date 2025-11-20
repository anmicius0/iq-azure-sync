// internal/api/iqserver.go
package api

import (
	"fmt"

	"github.com/anmicius0/iq-azure-sync/internal/config"
	"github.com/anmicius0/iq-azure-sync/internal/models"
	"go.uber.org/zap"
	"resty.dev/v3"
)

type IQServerClient struct {
	client   *resty.Client
	baseURL  string
	username string
	password string
}

func NewIQServerClient(cfg *config.Config) (*IQServerClient, error) {
	client := newRestClient(cfg)

	return &IQServerClient{
		client:   client,
		baseURL:  cfg.IQServerURL,
		username: cfg.IQUsername,
		password: cfg.IQPassword,
	}, nil
}

func (c *IQServerClient) GetApplications(orgID string) ([]models.IQApplication, error) {
	logger := zap.L().Named("iq-client")
	url := fmt.Sprintf("%s/api/v2/applications/organization/%s", c.baseURL, orgID)
	logger.Debug("get applications", zap.String("orgID", orgID))

	var response struct {
		Apps []models.IQApplication `json:"applications"`
	}

	resp, err := c.client.R().
		SetBasicAuth(c.username, c.password).
		SetResult(&response).
		Get(url)
	if e := logAPIError(logger, err, resp, "get applications", zap.String("orgID", orgID)); e != nil {
		return nil, e
	}
	logger.Debug("fetched iq applications", zap.Int("count", len(response.Apps)))
	return response.Apps, nil
}

func (c *IQServerClient) CreateApplication(name, repoURL, branch, orgID string) (string, error) {
	logger := zap.L().Named("iq-client")
	url := fmt.Sprintf("%s/api/v2/applications", c.baseURL)
	logger.Debug("create application", zap.String("appName", name), zap.String("orgID", orgID))

	payload := map[string]interface{}{
		"publicId":       name,
		"name":           name,
		"organizationId": orgID,
	}
	var newApp models.IQApplication

	resp, err := c.client.R().
		SetBasicAuth(c.username, c.password).
		SetBody(payload).
		SetResult(&newApp).
		Post(url)
	if e := logAPIError(logger, err, resp, "create application", zap.String("appName", name), zap.String("orgID", orgID)); e != nil {
		return "", e
	}
	logger.Debug("created application", zap.String("appID", newApp.ID))
	return newApp.ID, nil
}

func (c *IQServerClient) SetSourceControl(appID, repoURL, branch string) error {
	logger := zap.L().Named("iq-client")
	url := fmt.Sprintf("%s/api/v2/sourceControl/application/%s", c.baseURL, appID)
	logger.Debug("set source control", zap.String("appID", appID))

	payload := map[string]interface{}{
		"repositoryUrl":                   repoURL,
		"baseBranch":                      branch,
		"provider":                        "azure",
		"remediationPullRequestsEnabled":  true,
		"pullRequestCommentingEnabled":    true,
		"sourceControlEvaluationsEnabled": true,
	}

	resp, err := c.client.R().
		SetBasicAuth(c.username, c.password).
		SetBody(payload).
		Post(url)
	if e := logAPIError(logger, err, resp, "set source control", zap.String("appID", appID)); e != nil {
		return e
	}
	logger.Debug("set source control success", zap.String("appID", appID))
	return nil
}

func (c *IQServerClient) ScanApplication(appID, stageID, branchName string) error {
	logger := zap.L().Named("iq-client")
	url := fmt.Sprintf("%s/api/v2/evaluation/applications/%s/sourceControlEvaluation", c.baseURL, appID)
	logger.Debug("scan application", zap.String("appID", appID), zap.String("stageID", stageID))

	resp, err := c.client.R().
		SetBasicAuth(c.username, c.password).
		SetBody(map[string]interface{}{
			"stageId":    stageID,
			"branchName": branchName,
		}).
		Post(url)
	if e := logAPIError(logger, err, resp, "scan application", zap.String("appID", appID), zap.String("stageID", stageID)); e != nil {
		return e
	}
	logger.Debug("scan initiated", zap.String("appID", appID))
	return nil
}
