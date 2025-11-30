package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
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
		return nil, errors.New("org not found")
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

type ReportResult struct {
	Codebases       []string `json:"codebases"`
	BreakingChanges []string `json:"breakingChanges"`
}

func (a *App) GetReportData(reportRequests []RepoSearchResult) (map[string]ReportResult, error) {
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

func addUniqueToSlice(sliceInput []string, newItem string) []string {
	itemExists := slices.Contains(sliceInput, newItem)

	if itemExists {
		return sliceInput
	}
	return append(sliceInput, newItem)
}

func extractUsingRegex(inputString string, targetText string, nameCaptureGroup string) string {
	regexPattern := fmt.Sprintf(`(?m)%s\s*(?<%s>.*?)$`, targetText, nameCaptureGroup)
	regex := regexp.MustCompile(regexPattern)
	stringMatches := regex.FindStringSubmatch(inputString)

	if len(stringMatches) > 1 {
		dataIndex := regex.SubexpIndex("commitDataToExtract")

		if dataIndex != 0 {
			return stringMatches[dataIndex]
		}
	}
	return ""
}
