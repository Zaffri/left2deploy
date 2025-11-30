package main

import (
	"context"

	core "Left2deploy/lib"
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

func (a *App) RepoSearch(searchTerm string) ([]core.RepoSearchResult, error) {
	return core.RepoSearch(searchTerm)
}

func (a *App) GetReportData(reportRequests []core.RepoSearchResult) (map[string]core.ReportResult, error) {
	return core.GetReportData(reportRequests)
}
