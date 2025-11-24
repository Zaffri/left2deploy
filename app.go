package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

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

type RepoSearchResult struct {
	Name                string `json:"name"`
	LastDeployedVersion string `json:"lastDeployedVersion"`
	LatestVersion       string `json:"latestVersion"`
	TargetVersion       string `json:"targetVersion"`
}

func (a *App) RepoSearch(searchTerm string) ([]RepoSearchResult, error) {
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

	searchResults := []RepoSearchResult{}

	for _, repo := range repos {
		if repo.Name != nil {
			repoName := *repo.Name
			lastDeployedVersion, err := getRepoVariable(client, orgName, repoName, "LAST_DEPLOYED_VERSION")

			if err != nil {
				fmt.Println(err)
				errorMessage := fmt.Sprintf("Failed to fetch last deployed version for '%s'", repoName)
				return nil, errors.New(errorMessage)
			}

			// TODO: should it be latest commit instead (tag may not be created yet)?
			latestTag, err := getLatestTag(client, orgName, repoName)

			if err != nil {
				errorMessage := fmt.Sprintf("Failed to fetch latest version for '%s'", repoName)
				return nil, errors.New(errorMessage)
			}

			searchResult := RepoSearchResult{
				Name:                *repo.Name,
				LastDeployedVersion: lastDeployedVersion,
				LatestVersion:       latestTag,
				TargetVersion:       latestTag,
			}
			searchResults = append(searchResults, searchResult)
		}
	}

	return searchResults, nil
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

func getRepoVariable(client *github.Client, organisation string, repoName string, variableName string) (string, error) {
	variable, _, err := client.Actions.GetRepoVariable(context.Background(), organisation, repoName, variableName)

	if err != nil {
		// TODO: seems a bit brittle, find better way
		if strings.Contains(err.Error(), "404") {
			return "", nil
		}
		return "", errors.New("Failed to get variable")
	}

	return variable.Value, nil
}

func getLatestTag(client *github.Client, organisation string, repoName string) (string, error) {
	tags, _, err := client.Repositories.ListTags(context.Background(), organisation, repoName, nil)

	if err != nil {
		return "", err
	}

	if len(tags) == 0 {
		return "", nil
	}

	// Tags are in decending order
	latestTag := tags[0]

	if latestTag.Name == nil {
		return "", nil
	}

	fmt.Println(*latestTag.Name)

	return *latestTag.Name, nil
}
