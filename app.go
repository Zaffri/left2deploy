package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/google/go-github/v79/github"
	"golang.org/x/oauth2"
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

func (a *App) RepoSearch(searchTerm string) ([]string, error) {
	// TODO: take from user setup component instead - only for test atm!
	githubToken := os.Getenv("GH_CC_ORG_TOKEN")
	tokenSource := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: githubToken},
	)
	oauthClient := oauth2.NewClient(context.Background(), tokenSource)
	client := github.NewClient(oauthClient)

	// TODO: tidy up all errors returned, should be friendly for user
	myOrg, err := getCurrentOrg(client)

	if err != nil {
		return nil, err
	}

	orgName := myOrg.GetLogin()

	searchQuery := fmt.Sprintf("%s in:name org:%s", searchTerm, orgName)
	repoSearch, _, err := client.Search.Repositories(context.Background(), searchQuery, nil)
	repos := repoSearch.Repositories

	if err != nil {
		return nil, err
	}

	repoNames := []string{}

	for _, repo := range repos {
		if repo.Name != nil {
			repoName := *repo.Name
			repoNames = append(repoNames, repoName)
		}
	}

	return repoNames, nil
}

// Assuming that we are using org token
func getCurrentOrg(client *github.Client) (*github.Organization, error) {
	orgs, _, err := client.Organizations.List(context.Background(), "", nil)
	if err != nil {
		fmt.Println("Failed to list org repos", err)
		return nil, err
	}

	if len(orgs) == 0 {
		fmt.Println("No orgs found for token!")
		return nil, errors.New("Org not found")
	}

	myOrg := orgs[0]
	return myOrg, nil
}
