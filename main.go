package main

import (
	"context"
	"fmt"
	"os"

	"github.com/google/go-github/v79/github"
)

// TODO: hardcode just for testing...
const BRANCH = "master"
const OWNER = "Zaffri"
const REPO = "deploy-versions-test"
const VARIABLE_NAME = "LAST_DEPLOYED_VERSION"
const TARGET_VERSION = "v2.0.1"

func main() {
	githubToken := os.Getenv("GH_TOKEN")

	if githubToken == "" {
		fmt.Println("Github token envar 'GH_TOKEN' is empty")
		os.Exit(0)
	}

	client := github.NewClient(nil).WithAuthToken(githubToken)
	variable := getVariable(VARIABLE_NAME, client)

	fmt.Println("Last deployed version", variable.Value)
}

func getRepo(client *github.Client) *github.Repository {
	repo, _, err := client.Repositories.Get(context.Background(), OWNER, REPO)

	if err != nil {
		fmt.Println("Failed to list repos", err)
		os.Exit(0)
	}

	return repo
}

func getVariable(name string, client *github.Client) *github.ActionsVariable {
	variable, _, err := client.Actions.GetRepoVariable(context.Background(), OWNER, REPO, name)

	if err != nil {
		fmt.Println("Failed to get variable", err)
		os.Exit(0)
	}

	return variable
}
