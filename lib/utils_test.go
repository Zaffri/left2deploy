package core

import (
	"fmt"
	"testing"
)

func TestAddUniqueToSliceNew(t *testing.T) {
	input := []string{"item1"}
	newItem := "item2"
	result := addUniqueToSlice(input, newItem)

	if len(result) != 2 || result[1] != newItem {
		t.Errorf(`addUniqueToSlice(%s, %s) = %s, should add unique %s`, input, newItem, result, newItem)
	}
}

func TestAddUniqueToSliceExisting(t *testing.T) {
	input := []string{"item1"}
	newItem := "item1"
	result := addUniqueToSlice(input, newItem)

	if len(result) != 1 || result[0] != newItem {
		t.Errorf(`addUniqueToSlice(%s, %s) = %s, should not add existing %s`, input, newItem, result, newItem)
	}
}

func TestExtractUsingRegexWithResults(t *testing.T) {
	ticketTarget := "Closes:"
	ticketValue := "T-500"
	breakingTarget := "BREAKING CHANGES:"
	breakingChangeValue := "BEWARE BLAH BLAH"

	commitMessage := fmt.Sprintf(
		"Feat: we added that new thing.\n%s %s\n%s %s",
		ticketTarget,
		ticketValue,
		breakingTarget,
		breakingChangeValue,
	)

	ticketResult := extractUsingRegex(commitMessage, ticketTarget, "commitDataToExtract")
	breakingChangesResult := extractUsingRegex(commitMessage, breakingTarget, "commitDataToExtract")

	if ticketResult != ticketValue {
		t.Errorf(`extractUsingRegex(%s) = %s, should equal %s`, commitMessage, ticketResult, ticketValue)
	}

	if breakingChangesResult != breakingChangeValue {
		t.Errorf(`extractUsingRegex(%s) = %s, should equal %s`, commitMessage, breakingChangesResult, breakingChangeValue)
	}
}

func TestExtractUsingRegexNoResult(t *testing.T) {
	targetText := "Something:"

	commitMessage := "Feat: we added that new thing.\nCloses: T-500"
	result := extractUsingRegex(commitMessage, targetText, "commitDataToExtract")

	if result != "" {
		t.Errorf(`extractUsingRegex(%s) = %s, should be empty`, commitMessage, result)
	}
}
