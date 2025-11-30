package core

import (
	"fmt"
	"regexp"
	"slices"
)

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
