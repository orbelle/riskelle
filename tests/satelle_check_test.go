//go:build integration

package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/orbelle/riskelle/internal/report"
)

const satelleCheck = "../integrations/satelle/riskelle-risk-check.sh"

func runSatelleCheck(t *testing.T, dir, path string, args ...string) (int, string) {
	t.Helper()
	script, err := filepath.Abs(satelleCheck)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+path)
	out, err := cmd.CombinedOutput()
	if err != nil && cmd.ProcessState == nil {
		t.Fatalf("check: %v", err)
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

func scoreReport(t *testing.T, bin, dir string) report.Report {
	t.Helper()
	code, out, stderr := runScore(t, bin, dir, "--base", "main", "--head", "HEAD")
	if code != 0 {
		t.Fatalf("score exit %d: %s", code, stderr)
	}
	var r report.Report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("report: %v\n%s", err, out)
	}
	return r
}

func toolsOnly(t *testing.T, tools ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, tool := range tools {
		p, err := exec.LookPath(tool)
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		if err := os.Symlink(p, filepath.Join(dir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func fixtureChange(t *testing.T, rules string, lines int) string {
	t.Helper()
	base := map[string]string{"go.mod": "module example.com/m\n", "core/calc.go": numbered("package core // ", 40)}
	if rules != "" {
		base[".risk/rules.json"] = rules
	}
	dir := rulesFixture(t, base, map[string]string{
		"core/calc.go":      numbered("package core // ", 40+lines),
		"core/calc_test.go": numbered("package core // ", 4),
	})
	fixtureGit(t, dir, "switch", "--quiet", "topic")
	return dir
}

func TestSatelleCheck(t *testing.T) {
	binDir := t.TempDir()
	bin := buildRiskelle(t, binDir)
	path := binDir + string(os.PathListSeparator) + os.Getenv("PATH")

	t.Run("AC1 a Low change passes with its total and level", func(t *testing.T) {
		dir := fixtureChange(t, "", 4)
		r := scoreReport(t, bin, dir)
		if r.Level != "Low" {
			t.Fatalf("fixture scored %s, want Low", r.Level)
		}
		code, out := runSatelleCheck(t, dir, path, "main")
		want := "riskelle: total " + strconv.Itoa(r.Total) + ", level Low\n"
		if code != 0 || out != want {
			t.Errorf("exit %d output %q, want 0 %q", code, out, want)
		}
	})

	t.Run("AC1 a Medium change passes with its total and level", func(t *testing.T) {
		dir := fixtureChange(t, `{"levels": [{"min": 0, "level": "Low"}, {"min": 1, "level": "Medium"}, {"min": 99, "level": "High"}]}`, 120)
		r := scoreReport(t, bin, dir)
		if r.Level != "Medium" {
			t.Fatalf("fixture scored %s total %d, want Medium", r.Level, r.Total)
		}
		code, out := runSatelleCheck(t, dir, path, "main")
		want := "riskelle: total " + strconv.Itoa(r.Total) + ", level Medium\n"
		if code != 0 || out != want {
			t.Errorf("exit %d output %q, want 0 %q", code, out, want)
		}
	})

	t.Run("AC2 a High change fails with a finding naming the total and every trigger", func(t *testing.T) {
		token := "gh" + "p_" + strings.Repeat("A", 36)
		dir := rulesFixture(t,
			map[string]string{"go.mod": "module example.com/m\n", "config/app.env": "LOG_LEVEL=info\n"},
			map[string]string{
				"config/app.env": "LOG_LEVEL=info\nGITHUB_TOKEN=" + token + "\n",
			})
		fixtureGit(t, dir, "switch", "--quiet", "topic")
		r := scoreReport(t, bin, dir)
		if r.Level != "High" || len(r.Triggers) == 0 {
			t.Fatalf("fixture scored %s with triggers %v, want High with triggers", r.Level, r.Triggers)
		}
		code, out := runSatelleCheck(t, dir, path, "main")
		if code == 0 {
			t.Errorf("exit 0, want non-zero:\n%s", out)
		}
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if len(lines) != 1 {
			t.Fatalf("want one line, got:\n%s", out)
		}
		prefix := "SATELLE-FINDING riskelle-high total " + strconv.Itoa(r.Total) + ","
		if !strings.HasPrefix(lines[0], prefix) {
			t.Errorf("line %q, want prefix %q", lines[0], prefix)
		}
		for _, tr := range r.Triggers {
			want := tr.Class + " (" + tr.Why + ": " + strings.Join(tr.Paths, ", ") + ")"
			if !strings.Contains(lines[0], want) {
				t.Errorf("line %q does not name trigger %q", lines[0], want)
			}
		}
	})

	t.Run("AC3 riskelle missing from the PATH names it and finds nothing", func(t *testing.T) {
		dir := fixtureChange(t, "", 4)
		code, out := runSatelleCheck(t, dir, toolsOnly(t, "git", "jq"), "main")
		if code == 0 || !strings.Contains(out, "riskelle is not on the PATH") || strings.Contains(out, "SATELLE-FINDING") {
			t.Errorf("exit %d output %q, want non-zero naming riskelle and no finding", code, out)
		}
	})

	t.Run("AC3 a missing base ref names it and finds nothing", func(t *testing.T) {
		dir := fixtureChange(t, "", 4)
		code, out := runSatelleCheck(t, dir, path, "no-such-base")
		if code == 0 || !strings.Contains(out, "base ref no-such-base does not exist") || strings.Contains(out, "SATELLE-FINDING") {
			t.Errorf("exit %d output %q, want non-zero naming the base and no finding", code, out)
		}
	})
}

func TestAC4SatelleIntegrationHoldsOnlyTheCheck(t *testing.T) {
	entries, err := os.ReadDir("../integrations/satelle")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if len(names) != 1 || names[0] != "riskelle-risk-check.sh" {
		t.Errorf("integrations/satelle holds %v, want only riskelle-risk-check.sh", names)
	}
	oldGate := "riskelle-risk-" + "review"
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), oldGate) {
			t.Errorf("%s still tests the 1.x gate %s", f, oldGate)
		}
	}
}

func TestAC5ReadmeWiresTheSatelle2Check(t *testing.T) {
	raw, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(raw), "\n## With satelle\n")
	if !ok {
		t.Fatal("README has no satelle section")
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	for _, want := range []string{"riskelle-risk-check.sh", "{scripts}", "gates.toml", `kind = "check"`, "https://github.com/orbelle/satelle-2"} {
		if !strings.Contains(section, want) {
			t.Errorf("satelle section does not mention %q", want)
		}
	}
	for _, gone := range []string{"riskelle-risk-" + "review", "waive", "--add-tags", "tags", "estimate-risk"} {
		if strings.Contains(section, gone) {
			t.Errorf("satelle section still mentions %q", gone)
		}
	}
}
