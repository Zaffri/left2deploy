package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/go-github/v79/github"
	"golang.org/x/oauth2"
)

type RepoSearchResult struct {
	Name                string `json:"name"`
	LastDeployedVersion string `json:"lastDeployedVersion"`
	LatestVersion       string `json:"latestVersion"`
	TargetVersion       string `json:"targetVersion"`
	UntaggedCommits     bool   `json:"untaggedCommits"`
}

func RepoSearch(githubToken, searchTerm string) ([]RepoSearchResult, error) {
	tokenSource := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: githubToken},
	)
	oauthClient := oauth2.NewClient(context.Background(), tokenSource)
	client := github.NewClient(oauthClient)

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

			latestTag, latestTagTimestamp, err := getLatestTag(client, orgName, repoName)

			if err != nil {
				errorMessage := fmt.Sprintf("Failed to fetch latest version for '%s'", repoName)
				return nil, errors.New(errorMessage)
			}

			untaggedCommits := getLatestCommitAndCheckUntagged(client, latestTagTimestamp, orgName, repoName)

			searchResult := RepoSearchResult{
				Name:                *repo.Name,
				LastDeployedVersion: lastDeployedVersion,
				LatestVersion:       latestTag,
				TargetVersion:       latestTag,
				UntaggedCommits:     untaggedCommits,
			}
			searchResults = append(searchResults, searchResult)
		}
	}

	return searchResults, nil
}
