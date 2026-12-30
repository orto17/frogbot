package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const ciTagTestCommit = "6198a6294722fdc75a570aac505784d2ec0d1818"

func clearCiTagEnv(t *testing.T) {
	for _, name := range []string{"GITHUB_REF_TYPE", "GITHUB_REF_NAME", "GITHUB_SHA", "CI_COMMIT_TAG", "CI_COMMIT_SHA", "BITBUCKET_TAG", "BITBUCKET_COMMIT", "BUILD_SOURCEBRANCH", "BUILD_SOURCEVERSION"} {
		t.Setenv(name, "")
	}
}

func TestGetCiTagForCommit(t *testing.T) {
	testCases := []struct {
		name     string
		env      map[string]string
		commit   string
		expected string
	}{
		{name: "GitHub tag run", env: map[string]string{"GITHUB_REF_TYPE": "tag", "GITHUB_REF_NAME": "v1.2.3", "GITHUB_SHA": ciTagTestCommit}, commit: ciTagTestCommit, expected: "v1.2.3"},
		{name: "GitHub branch run", env: map[string]string{"GITHUB_REF_TYPE": "branch", "GITHUB_REF_NAME": "main", "GITHUB_SHA": ciTagTestCommit}, commit: ciTagTestCommit},
		{name: "GitLab tag run", env: map[string]string{"CI_COMMIT_TAG": "v2.0.0", "CI_COMMIT_SHA": ciTagTestCommit}, commit: ciTagTestCommit, expected: "v2.0.0"},
		{name: "Bitbucket tag run", env: map[string]string{"BITBUCKET_TAG": "v3.0.0", "BITBUCKET_COMMIT": ciTagTestCommit}, commit: ciTagTestCommit, expected: "v3.0.0"},
		{name: "Azure tag run", env: map[string]string{"BUILD_SOURCEBRANCH": "refs/tags/v4.0.0", "BUILD_SOURCEVERSION": ciTagTestCommit}, commit: ciTagTestCommit, expected: "v4.0.0"},
		{name: "Azure branch run", env: map[string]string{"BUILD_SOURCEBRANCH": "refs/heads/main", "BUILD_SOURCEVERSION": ciTagTestCommit}, commit: ciTagTestCommit},
		{name: "Tag points at another commit", env: map[string]string{"CI_COMMIT_TAG": "v2.0.0", "CI_COMMIT_SHA": "0000000000000000000000000000000000000000"}, commit: ciTagTestCommit},
		{name: "Commit hash is case insensitive", env: map[string]string{"CI_COMMIT_TAG": "v2.0.0", "CI_COMMIT_SHA": "6198A6294722FDC75A570AAC505784D2EC0D1818"}, commit: ciTagTestCommit, expected: "v2.0.0"},
		{name: "Empty commit", env: map[string]string{"CI_COMMIT_TAG": "v2.0.0", "CI_COMMIT_SHA": ""}, commit: ""},
		{name: "No CI variables", commit: ciTagTestCommit},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			clearCiTagEnv(t)
			for name, value := range testCase.env {
				t.Setenv(name, value)
			}
			assert.Equal(t, testCase.expected, getCiTagForCommit(testCase.commit))
		})
	}
}
