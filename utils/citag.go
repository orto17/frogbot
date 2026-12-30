package utils

import (
	"os"
	"strings"
)

const azureTagRefPrefix = "refs/tags/"

var ciTagDetectors = []func() (tag, commit string){
	func() (string, string) {
		if os.Getenv("GITHUB_REF_TYPE") != "tag" {
			return "", ""
		}
		return os.Getenv("GITHUB_REF_NAME"), os.Getenv("GITHUB_SHA")
	},
	func() (string, string) { return os.Getenv("CI_COMMIT_TAG"), os.Getenv("CI_COMMIT_SHA") },
	func() (string, string) { return os.Getenv("BITBUCKET_TAG"), os.Getenv("BITBUCKET_COMMIT") },
	func() (string, string) {
		ref := os.Getenv("BUILD_SOURCEBRANCH")
		if !strings.HasPrefix(ref, azureTagRefPrefix) {
			return "", ""
		}
		return strings.TrimPrefix(ref, azureTagRefPrefix), os.Getenv("BUILD_SOURCEVERSION")
	},
}

// Returns the tag the CI run was triggered on, only if it points at the scanned commit.
func getCiTagForCommit(commitHash string) string {
	if commitHash == "" {
		return ""
	}
	for _, detect := range ciTagDetectors {
		tag, commit := detect()
		if tag != "" && strings.EqualFold(commit, commitHash) {
			return tag
		}
	}
	return ""
}
