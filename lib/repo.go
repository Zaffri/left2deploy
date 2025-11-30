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
