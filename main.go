package main

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"

	"github.com/google/go-github/v79/github"
)

// TODO: hardcode just for testing...
const BRANCH = "master"
const OWNER = "Zaffri"
const REPO = "deploy-versions-test"
const VARIABLE_NAME = "LAST_DEPLOYED_VERSION"
const TARGET_VERSION = "v2.0.1"

// Will be configurable by user, same with dataToExtract
const commitsToIgnore = "chore.*release"

var dataToExtract map[string]string = map[string]string{
	"Tickets":                   "Closes:",
	"Additional deploy actions": "BREAKING CHANGE:",
}

func main() {
	githubToken := os.Getenv("GH_TOKEN")

	if githubToken == "" {
		fmt.Println("Github token envar 'GH_TOKEN' is empty")
		os.Exit(0)
	}

	client := github.NewClient(nil).WithAuthToken(githubToken)
	lastDeployedVariable := getRepoVariable(client, VARIABLE_NAME)

	fmt.Println("Last deployed version", lastDeployedVariable.Value)
	fmt.Println("-------")

	commits := getCommitDiff(client, lastDeployedVariable.Value, TARGET_VERSION)

	results := extraCommitData(commits, dataToExtract)
	printData(results)
}

func getRepo(client *github.Client) *github.Repository {
	repo, _, err := client.Repositories.Get(context.Background(), OWNER, REPO)

	if err != nil {
		fmt.Println("Failed to list repos", err)
		os.Exit(0)
	}

	return repo
}

func getRepoVariable(client *github.Client, name string) *github.ActionsVariable {
	variable, _, err := client.Actions.GetRepoVariable(context.Background(), OWNER, REPO, name)

	if err != nil {
		fmt.Println("Failed to get variable", err)
		os.Exit(0)
	}

	return variable
}

func getCommitDiff(client *github.Client, lastDeployedVersion string, targetVersion string) []string {
	comparison, _, err := client.Repositories.CompareCommits(context.Background(), OWNER, REPO, lastDeployedVersion, targetVersion, nil)

	if err != nil {
		fmt.Println("Failed to fetch target repo", err)
		os.Exit(0)
	}

	commitsDiff := comparison.Commits
	filteredCommits := []string{}

	// TODO: consider pagination...
	for _, va := range commitsDiff {
		commitMessage := ""

		if va.Commit.Message != nil {
			commitMessage = *va.Commit.Message
			// TODO: filter out chore commits - can add configurability for filter later
			isChoreCommit, err := regexp.MatchString(commitsToIgnore, commitMessage)

			if err != nil {
				fmt.Println("Unable to check commits message", err)
				os.Exit(0)
			}

			if !isChoreCommit {
				filteredCommits = append(filteredCommits, commitMessage)
				// fmt.Printf("[COMMIT] %d\n%s\n\n", index+1, commitMessage)
			}
		}
	}

	return filteredCommits
}

func extraCommitData(commits []string, dataToExtract map[string]string) map[string][]string {
	result := make(map[string][]string)

	for label, pattern := range dataToExtract {
		regexPattern := fmt.Sprintf(`(?m)%s\s*(?<commitDataToExtract>.*?)$`, pattern)
		regex := regexp.MustCompile(regexPattern)

		// fmt.Println(regexPattern)
		// fmt.Println(label)
		for _, commitMessage := range commits {
			stringMatches := regex.FindStringSubmatch(commitMessage)
			// fmt.Printf("message: %s\nmatches: %s (%d)\npattern: %s---------------\n\n", commitMessage, stringMatches, len(stringMatches), regexPattern)

			if len(stringMatches) > 1 {
				dataIndex := regex.SubexpIndex("commitDataToExtract")

				if dataIndex != 0 {
					currentCommitData := stringMatches[dataIndex]
					currentSlice := result[label]
					alreadyExists := slices.Contains(currentSlice, currentCommitData)

					if !alreadyExists {
						// fmt.Printf("Debug - exists %b, val:%s\n\n", alreadyExists, currentCommitData)
						result[label] = append(result[label], currentCommitData)
					}
				}
			}
		}
	}

	return result
}

func printData(data map[string][]string) {
	for label, items := range data {
		fmt.Println(label)
		for _, item := range items {
			fmt.Println(item)
		}
		fmt.Println("-----------------")
	}
}
