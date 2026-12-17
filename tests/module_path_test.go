//go:build integration

package tests

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const modulePath = "github.com/orbelle/riskelle"

func TestAC1GoModNamesOrbelleModule(t *testing.T) {
	data, err := os.ReadFile("../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(data), "\n")
	if want := "module " + modulePath; first != want {
		t.Errorf("go.mod module line = %q, want %q", first, want)
	}
}

func TestAC2TrackedFilesOutsideSatelleNameNoOldModulePath(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	old := "bobmcallan" + "/riskelle"
	cmd := exec.Command("git", "grep", "-l", "-F", old, "--", ".", ":!.satelle")
	cmd.Dir = ".."
	out, err := cmd.Output()
	if err == nil {
		t.Errorf("tracked files still name %s:\n%s", old, out)
		return
	}
	if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || len(bytes.TrimSpace(out)) != 0 {
		t.Fatalf("git grep: %v\n%s", err, out)
	}
}
