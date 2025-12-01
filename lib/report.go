package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/google/go-github/v79/github"
	"golang.org/x/oauth2"
)

type ReportResult struct {
	Codebases       []string `json:"codebases"`
	BreakingChanges []string `json:"breakingChanges"`
}

func GetReportData(reportRequests []RepoSearchResult) (map[string]ReportResult, error) {
	if len(reportRequests) == 0 {
		return map[string]ReportResult{}, nil
	}

	githubToken := os.Getenv("GH_CC_ORG_TOKEN")
	tokenSource := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: githubToken},
	)
	oauthClient := oauth2.NewClient(context.Background(), tokenSource)
	client := github.NewClient(oauthClient)

	myOrg, err := getCurrentOrg(client)

	if err != nil {
		fmt.Println(err)
		return nil, errors.New("failed to fetch report data")
	}

	orgName := myOrg.GetLogin()
	reportResults := map[string]ReportResult{}

	for _, reportRequest := range reportRequests {
		err := getCommitDiff(reportResults, client, orgName, reportRequest.Name, reportRequest.LastDeployedVersion, reportRequest.TargetVersion)

		if err != nil {
			fmt.Println(err)
			return nil, errors.New("failed to fetch report data")
		}
	}
	return reportResults, nil
}

func getCommitDiff(reportResults map[string]ReportResult, client *github.Client, organisation string, repoName string, lastDeployedVersion string, targetVersion string) error {
	comparison, _, err := client.Repositories.CompareCommits(context.Background(), organisation, repoName, lastDeployedVersion, targetVersion, nil)

	if err != nil {
		fmt.Println("Failed to fetch target repo", err)
		return errors.New("unable to fetch data required for report")
	}

	commitsDiff := comparison.Commits
	filteredCommits := []string{}

	// TODO: consider pagination...
	for _, repoCommit := range commitsDiff {
		commitMessage := ""

		if repoCommit.Commit.Message != nil {
			commitMessage = *repoCommit.Commit.Message
			// TODO: filter out chore commits - can add configurability for filter later
			const commitsToIgnore = "chore.*release"
			isChoreCommit, err := regexp.MatchString(commitsToIgnore, commitMessage)

			if err != nil {
				fmt.Println("Unable to check commits message", err)
				return errors.New("failed to extract data from commit messages")
			}

			if !isChoreCommit {
				addToResult(reportResults, repoName, commitMessage)
				filteredCommits = append(filteredCommits, commitMessage)
			}
		}
	}

	return nil
}

func addToResult(reportResults map[string]ReportResult, repoName string, commitMessage string) {
	// TODO: make configurable
	ticketText := "Closes:"
	breakingChangesText := "BREAKING CHANGE:"

	ticketData := extractUsingRegex(commitMessage, ticketText, "commitDataToExtract")
	breakingChangeData := extractUsingRegex(commitMessage, breakingChangesText, "commitDataToExtract")

	if ticketData == "" {
		return
	}

	_, ok := reportResults[ticketData]

	if ok {
		updatedRepos := addUniqueToSlice(reportResults[ticketData].Codebases, repoName)
		updatedBreakingChanges := reportResults[ticketData].BreakingChanges

		if breakingChangeData != "" {
			updatedBreakingChanges = addUniqueToSlice(reportResults[ticketData].BreakingChanges, breakingChangeData)
		}

		reportResults[ticketData] = ReportResult{
			Codebases:       updatedRepos,
			BreakingChanges: updatedBreakingChanges,
		}
	} else {
		updatedBreakingChanges := []string{}

		if breakingChangeData != "" {
			updatedBreakingChanges = []string{breakingChangeData}
		}

		reportResults[ticketData] = ReportResult{
			Codebases:       []string{repoName},
			BreakingChanges: updatedBreakingChanges,
		}
	}
}
