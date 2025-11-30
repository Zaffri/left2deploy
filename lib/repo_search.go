package core

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/google/go-github/v79/github"
	"golang.org/x/oauth2"
)

type RepoSearchResult struct {
	Name                string `json:"name"`
	LastDeployedVersion string `json:"lastDeployedVersion"`
	LatestVersion       string `json:"latestVersion"`
	TargetVersion       string `json:"targetVersion"`
}

func RepoSearch(searchTerm string) ([]RepoSearchResult, error) {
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
