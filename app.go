package main

import (
	"context"

	core "github.com/zaffri/left2deploy/lib"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) RepoSearch(githubToken string, searchTerm string) ([]core.RepoSearchResult, error) {
	return core.RepoSearch(githubToken, searchTerm)
}

func (a *App) GetReportData(githubToken string, reportRequests []core.RepoSearchResult) (map[string]core.ReportResult, error) {
	return core.GetReportData(githubToken, reportRequests)
}

func (a *App) StoreGithubToken(token string) (bool, error) {
	return core.StoreSecret(token)
}

func (a *App) GetGithubToken() (string, error) {
	return core.GetSecret()
}
