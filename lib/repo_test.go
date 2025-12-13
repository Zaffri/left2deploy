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

	if result != 1 {
		t.Errorf(`TesthasUntaggedCommitsTrue() = %d should equal %d`, result, 1)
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

	if result != 0 {
		t.Errorf(`TestHasUntaggedCommitsFalse() = %d should equal %d`, result, 0)
	}
}

func TestHasUntaggedCommitsNoData(t *testing.T) {
	tagDate := time.Date(2025, 12, 9, 0, 0, 0, 0, &location)
	latestCommit := github.RepositoryCommit{}
	latestTagTimestamp := github.Timestamp{tagDate}

	result := hasUntaggedCommits(latestCommit, latestTagTimestamp)

	if result != 2 {
		t.Errorf(`TestHasUntaggedCommitsNoData() = %d should equal %d`, result, 2)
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

	if result != 2 {
		t.Errorf(`TestHasUntaggedCommitsNoTagTimestamp() = %d should equal %d`, result, 2)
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

	if result != 2 {
		t.Errorf(`TestHasUntaggedCommitsNoCommitTimestamp() = %d should equal %d`, result, 2)
	}
}
