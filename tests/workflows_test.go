//go:build integration

package tests

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func workflowLines(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(string(raw), "\n")
}

func TestNoWorkflowRunsOnABranchPushOrRunsTests(t *testing.T) {
	paths, err := filepath.Glob("../.github/workflows/*.y*ml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("workflows = %v, %v", paths, err)
	}
	for _, path := range paths {
		lines := workflowLines(t, path)
		for i, line := range lines {
			if strings.HasPrefix(line, "on: ") {
				t.Errorf("%s: %q, want its events listed one to a line", path, line)
			}
			if strings.HasPrefix(line, "  push:") && (line != "  push:" || !strings.HasPrefix(lines[i+1], "    tags:")) {
				t.Errorf("%s runs on a push to a branch", path)
			}
			if strings.HasPrefix(line, "    branches") {
				t.Errorf("%s names branches: %q", path, line)
			}
			if strings.Contains(line, "go test") || strings.Contains(line, "go vet") {
				t.Errorf("%s tests riskelle: %q", path, line)
			}
		}
	}
}

func TestReleaseWorkflowSteps(t *testing.T) {
	var got []string
	for _, line := range workflowLines(t, "../.github/workflows/release.yml") {
		if step, ok := strings.CutPrefix(line, "      - "); ok {
			got = append(got, step)
		}
	}
	want := []string{
		"uses: actions/checkout@v5",
		"uses: actions/setup-go@v6",
		"name: tag must be on main",
		"name: build archives",
		"name: release binary reports the tag",
		"name: publish release",
		"uses: actions/checkout@v5",
		"name: stage site",
		"uses: actions/configure-pages@v5",
		"uses: actions/jekyll-build-pages@v1",
		"uses: actions/upload-pages-artifact@v4",
		"id: deployment",
	}
	if !slices.Equal(got, want) {
		t.Errorf("steps of release.yml = %q, want %q", got, want)
	}
}

func TestReadmeSaysGitHubRunsNoTests(t *testing.T) {
	raw, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := "No GitHub workflow runs riskelle's tests."; !strings.Contains(string(raw), want) {
		t.Errorf("README.md does not say %q", want)
	}
}
