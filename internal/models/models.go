// internal/models/models.go
package models

// AzureProject represents a project from the Azure DevOps API.
type AzureProject struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AzureRepo represents a repository within an Azure DevOps project.
type AzureRepo struct {
	RemoteURL string `json:"remoteUrl"`
}

// IQApplication represents an application from the IQ Server API.
type IQApplication struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SyncStats holds statistics for a synchronization run.
type SyncStats struct {
	Created int32
	Scanned int32
	Errors  int32
}
