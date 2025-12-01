package core

import (
	"reflect"
	"testing"
)

func TestAddToResultNew(t *testing.T) {
	reportResults := map[string]ReportResult{}
	commitMessage := "Feat: new feature!\nCloses: T-100\nBREAKING CHANGE: BOOM123"
	repoName := "Repo-1"

	addToResult(reportResults, repoName, commitMessage)

	expected := map[string]ReportResult{
		"T-100": {
			Codebases:       []string{"Repo-1"},
			BreakingChanges: []string{"BOOM123"},
		},
	}

	if !reflect.DeepEqual(reportResults, expected) {
		t.Errorf(`addToResult() = %s should equal %s`, reportResults, expected)
	}
}

func TestAddToResultAppendCodebase(t *testing.T) {
	reportResults := map[string]ReportResult{
		"T-100": {
			Codebases:       []string{"Repo-1"},
			BreakingChanges: []string{"BOOM123"},
		},
	}
	commitMessage := "Feat: new feature!\nCloses: T-100"
	repoName := "Repo-2"

	addToResult(reportResults, repoName, commitMessage)

	expected := map[string]ReportResult{
		"T-100": {
			Codebases:       []string{"Repo-1", "Repo-2"},
			BreakingChanges: []string{"BOOM123"},
		},
	}

	if !reflect.DeepEqual(reportResults, expected) {
		t.Errorf(`addToResult() = %s should equal %s`, reportResults, expected)
	}
}

func TestAddToResultAppendBreakingChange(t *testing.T) {
	reportResults := map[string]ReportResult{
		"T-100": {
			Codebases:       []string{"Repo-1"},
			BreakingChanges: []string{"BOOM123"},
		},
	}
	commitMessage := "Feat: new feature!\nCloses: T-100\nBREAKING CHANGE: ANOTHERBOOM"
	repoName := "Repo-1"

	addToResult(reportResults, repoName, commitMessage)

	expected := map[string]ReportResult{
		"T-100": {
			Codebases:       []string{"Repo-1"},
			BreakingChanges: []string{"BOOM123", "ANOTHERBOOM"},
		},
	}

	if !reflect.DeepEqual(reportResults, expected) {
		t.Errorf(`addToResult() = %s should equal %s`, reportResults, expected)
	}
}

func TestAddToResultAppendBoth(t *testing.T) {
	reportResults := map[string]ReportResult{
		"T-100": {
			Codebases:       []string{"Repo-1"},
			BreakingChanges: []string{"BOOM123"},
		},
	}
	commitMessage := "Feat: new feature!\nCloses: T-100\nBREAKING CHANGE: ANOTHERANOTHER..BOOM"
	repoName := "Repo-100"

	addToResult(reportResults, repoName, commitMessage)

	expected := map[string]ReportResult{
		"T-100": {
			Codebases:       []string{"Repo-1", "Repo-100"},
			BreakingChanges: []string{"BOOM123", "ANOTHERANOTHER..BOOM"},
		},
	}

	if !reflect.DeepEqual(reportResults, expected) {
		t.Errorf(`addToResult() = %s should equal %s`, reportResults, expected)
	}
}
