package core

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/go-github/v79/github"
)

func getRepoVariable(client *github.Client, organisation string, repoName string, variableName string) (string, error) {
	variable, _, err := client.Actions.GetRepoVariable(context.Background(), organisation, repoName, variableName)

	if err != nil {
		// TODO: seems a bit brittle, find better way
		if strings.Contains(err.Error(), "404") {
			return "", nil
		}
		return "", errors.New("failed to get variable")
	}

	return variable.Value, nil
}

func getCommitByHash(client *github.Client, organisation string, repoName string, hash string) (*github.RepositoryCommit, error) {
	commit, _, err := client.Repositories.GetCommit(context.Background(), organisation, repoName, hash, nil)
	return commit, err
}

func getLatestTag(client *github.Client, organisation string, repoName string) (string, github.Timestamp, error) {
	tags, _, err := client.Repositories.ListTags(context.Background(), organisation, repoName, nil)

	if err != nil {
		return "", github.Timestamp{}, err
	}

	if len(tags) == 0 {
		return "", github.Timestamp{}, nil
	}

	// Tags are in decending order
	latestTag := tags[0]

	if latestTag.Name == nil {
		return "", github.Timestamp{}, nil
	}

	tagCommit := latestTag.GetCommit()
	var tagTimestamp github.Timestamp

	// tagCommit contains limited details (can be omitted), if we dont have it then use separate fetch to try grab full commit
	if tagCommit.SHA != nil && tagCommit.Committer == nil {
		commit, err := getCommitByHash(client, organisation, repoName, *tagCommit.SHA)

		if err == nil {
			if commit.Commit.Committer != nil && commit.Commit.Committer.Date != nil {
				tagTimestamp = *commit.Commit.Committer.Date
			}
		} else {
			fmt.Println("Warning unable to get the commit date!")
		}
	}

	return *latestTag.Name, tagTimestamp, nil
}

func getLatestCommit(client *github.Client, organisation string, repoName string) (github.RepositoryCommit, error) {
	commits, _, err := client.Repositories.ListCommits(context.Background(), organisation, repoName, nil)

	if err != nil {
		return github.RepositoryCommit{}, err
	}

	if len(commits) == 0 || commits[0] == nil {
		return github.RepositoryCommit{}, nil
	}

	return *commits[0], nil
}

func hasUntaggedCommits(commit github.RepositoryCommit, tagTimestamp github.Timestamp) bool {
	if commit.Commit != nil && commit.Commit.Committer != nil && commit.Commit.Committer.Date != nil {
		commitDate := *commit.Commit.Committer.Date

		if commitDate.After(tagTimestamp.Time) {
			return true
		}
	} else {
		// TODO: if we cant determine if there are untagged commits, set to true for now - could use enum later e.g. (0: false, 1: true, 2: cant tell)
		fmt.Println("We dont have data neccessary to check, could have additional commits - dont want to stop the world..")
		return true
	}

	return false
}

func getLatestCommitAndCheckUntagged(client *github.Client, latestTagTimestamp github.Timestamp, orgName string, repoName string) bool {
	latestCommit, err := getLatestCommit(client, orgName, repoName)
	var untaggedCommits bool = false

	if err == nil {
		untaggedCommits = hasUntaggedCommits(latestCommit, latestTagTimestamp)
	} else {
		fmt.Println("error occurred, could have additional commits", err)
		untaggedCommits = true
	}

	return untaggedCommits
}
