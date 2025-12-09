package core

import (
	"testing"
	"time"

	"github.com/google/go-github/v79/github"
)

var location = time.Location{}

func TestHasUntaggedCommitsTrue(t *testing.T) {
	commitDate := time.Date(2025, 12, 9, 0, 0, 0, 0, &location)
	tagDate := time.Date(2025, 12, 8, 0, 0, 0, 0, &location)

	latestCommit := github.RepositoryCommit{
		Commit: &github.Commit{
			Committer: &github.CommitAuthor{
				Date: &github.Timestamp{commitDate},
			},
		},
	}

	latestTagTimestamp := github.Timestamp{tagDate}

	result := hasUntaggedCommits(latestCommit, latestTagTimestamp)

	if !result {
		t.Errorf(`TesthasUntaggedCommitsTrue() = %t should equal %t`, result, true)
	}
}

func TestHasUntaggedCommitsFalse(t *testing.T) {
	commitDate := time.Date(2025, 12, 1, 0, 0, 0, 0, &location)
	tagDate := time.Date(2025, 12, 9, 0, 0, 0, 0, &location)

	latestCommit := github.RepositoryCommit{
		Commit: &github.Commit{
			Committer: &github.CommitAuthor{
				Date: &github.Timestamp{commitDate},
			},
		},
	}

	latestTagTimestamp := github.Timestamp{tagDate}

	result := hasUntaggedCommits(latestCommit, latestTagTimestamp)

	if result {
		t.Errorf(`TestHasUntaggedCommitsFalse() = %t should equal %t`, result, false)
	}
}

func TestHasUntaggedCommitsNoData(t *testing.T) {
	tagDate := time.Date(2025, 12, 9, 0, 0, 0, 0, &location)
	latestCommit := github.RepositoryCommit{}
	latestTagTimestamp := github.Timestamp{tagDate}

	result := hasUntaggedCommits(latestCommit, latestTagTimestamp)

	if !result {
		t.Errorf(`TestHasUntaggedCommitsNoData() = %t should equal %t`, result, true)
	}
}

func TestHasUntaggedCommitsNoTagTimestamp(t *testing.T) {
	commitDate := time.Date(2025, 12, 1, 0, 0, 0, 0, &location)

	latestCommit := github.RepositoryCommit{
		Commit: &github.Commit{
			Committer: &github.CommitAuthor{
				Date: &github.Timestamp{commitDate},
			},
		},
	}

	latestTagTimestamp := github.Timestamp{}

	result := hasUntaggedCommits(latestCommit, latestTagTimestamp)

	if !result {
		t.Errorf(`TestHasUntaggedCommitsNoTagTimestamp() = %t should equal %t`, result, true)
	}
}

func TestHasUntaggedCommitsNoCommitTimestamp(t *testing.T) {
	tagDate := time.Date(2025, 12, 9, 0, 0, 0, 0, &location)

	latestCommit := github.RepositoryCommit{
		Commit: &github.Commit{
			Committer: &github.CommitAuthor{},
		},
	}

	latestTagTimestamp := github.Timestamp{tagDate}

	result := hasUntaggedCommits(latestCommit, latestTagTimestamp)

	if !result {
		t.Errorf(`TestHasUntaggedCommitsNoCommitTimestamp() = %t should equal %t`, result, true)
	}
}
