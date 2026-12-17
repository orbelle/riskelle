//go:build integration

package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "github.com/orbelle/riskelle"

func TestAC1GoModNamesTheOrbelleModule(t *testing.T) {
	root := git(t, ".", "rev-parse", "--show-toplevel")
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	first := strings.SplitN(string(raw), "\n", 2)[0]
	if first != "module "+modulePath {
		t.Errorf("go.mod module line = %q, want %q", first, "module "+modulePath)
	}
}

func TestAC2NoTrackedFileNamesTheOldModule(t *testing.T) {
	root := git(t, ".", "rev-parse", "--show-toplevel")
	old := "bobmcallan" + "/riskelle"
	out, err := exec.Command("git", "-C", root, "grep", "-n", "-F", old, "--", ".", ":(exclude).satelle").CombinedOutput()
	if err == nil {
		t.Errorf("tracked files still name %s:\n%s", old, out)
	} else if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 {
		t.Fatalf("git grep: %v\n%s", err, out)
	}
}

func TestAC3SourceIsFormattedTidyAndVetted(t *testing.T) {
	root := git(t, ".", "rev-parse", "--show-toplevel")
	for _, args := range [][]string{
		{"gofmt", "-l", "."},
		{"go", "mod", "tidy", "-diff"},
		{"go", "vet", "./..."},
		{"go", "build", "-o", filepath.Join(t.TempDir(), "riskelle"), "./cmd/riskelle"},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("%s: %v\n%s", strings.Join(args, " "), err, out)
		} else if len(strings.TrimSpace(string(out))) > 0 {
			t.Errorf("%s printed output:\n%s", strings.Join(args, " "), out)
		}
	}
}

func TestAC4ReleaseLdflagsVersionIsReported(t *testing.T) {
	const want = "v9.8.7-module"
	bin := buildRiskelle(t, t.TempDir(), "-ldflags", "-X "+modulePath+"/internal/version.version="+want)
	out, err := exec.Command(bin, "version").Output()
	if err != nil {
		t.Fatalf("riskelle version: %v", err)
	}
	if !strings.HasPrefix(string(out), "riskelle "+want) {
		t.Errorf("riskelle version = %q, want prefix %q", out, "riskelle "+want)
	}
}
