package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestParseConfigYAML(t *testing.T) {
	parsed, err := parseConfigYAML([]byte(`---
defaults: &ignored
- heads/tmp
integration-branches:
- "heads/main"
- heads/release
ignore: *ignored
max_commits: 12
`))
	if err != nil {
		t.Fatalf("parseConfigYAML returned error: %v", err)
	}

	if got, want := []string(*parsed.IntegrationBranches), []string{"heads/main", "heads/release"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("integration branches = %v, want %v", got, want)
	}
	if got, want := []string(*parsed.Ignore), []string{"heads/tmp"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ignore = %v, want %v", got, want)
	}
	if parsed.MaxCommits == nil || *parsed.MaxCommits != 12 {
		t.Fatalf("max_commits = %v; want 12", parsed.MaxCommits)
	}
}

func TestParseConfigYAMLBranchListScalars(t *testing.T) {
	parsed, err := parseConfigYAML([]byte(`integration-branches: main
ignore: topic
`))
	if err != nil {
		t.Fatalf("parseConfigYAML returned error: %v", err)
	}

	if got, want := []string(*parsed.IntegrationBranches), []string{"main"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("integration branches = %v, want %v", got, want)
	}
	if got, want := []string(*parsed.Ignore), []string{"topic"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ignore = %v, want %v", got, want)
	}
}

func TestParseConfigYAMLBranchListNullAndEmptyScalars(t *testing.T) {
	parsed, err := parseConfigYAML([]byte("integration-branches:\nignore: ''\n"))
	if err != nil {
		t.Fatalf("parseConfigYAML returned error: %v", err)
	}

	if parsed.IntegrationBranches != nil {
		t.Fatalf("integration branches = %v, want nil for null field", []string(*parsed.IntegrationBranches))
	}
	if got := []string(*parsed.Ignore); len(got) != 0 {
		t.Fatalf("ignore = %v, want empty", got)
	}
}

func TestBranchListUnmarshalYAMLNull(t *testing.T) {
	var branches branchList
	if err := yaml.Unmarshal([]byte("null\n"), &branches); err != nil {
		t.Fatalf("yaml.Unmarshal returned error: %v", err)
	}
	if len(branches) != 0 {
		t.Fatalf("branches = %v, want empty", branches)
	}
}

func TestParseConfigYAMLInvalidBranchList(t *testing.T) {
	if _, err := parseConfigYAML([]byte("integration-branches: {main: true}\n")); err == nil {
		t.Fatal("parseConfigYAML returned nil error, want invalid branch-list error")
	}
}

func TestLoadConfigPrefersWthConfigFile(t *testing.T) {
	dir := t.TempDir()
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatalf("Chdir cleanup returned error: %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir returned error: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, legacyConfigFileName), []byte("max_commits: 2\n"), 0o644); err != nil {
		t.Fatalf("WriteFile legacy config returned error: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte("max_commits: 7\n"), 0o644); err != nil {
		t.Fatalf("WriteFile config returned error: %v", err)
	}

	config, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig returned error: %v", err)
	}
	if got, want := config.MaxCommits, 7; got != want {
		t.Fatalf("MaxCommits = %d, want %d", got, want)
	}
}

func TestLoadConfigFallsBackToLegacyWtfConfigFile(t *testing.T) {
	dir := t.TempDir()
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatalf("Chdir cleanup returned error: %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir returned error: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, legacyConfigFileName), []byte("max_commits: 3\n"), 0o644); err != nil {
		t.Fatalf("WriteFile legacy config returned error: %v", err)
	}

	config, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig returned error: %v", err)
	}
	if got, want := config.MaxCommits, 3; got != want {
		t.Fatalf("MaxCommits = %d, want %d", got, want)
	}
}

func TestLoadConfigNormalizesRemoteBranchNames(t *testing.T) {
	dir := t.TempDir()
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatalf("Chdir cleanup returned error: %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir returned error: %v", err)
	}

	configData := `integration-branches:
- heads/main
- remotes/upstream/main
- origin/stable
ignore: [remotes/origin/topic, heads/tmp, origin/wip]
`
	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte(configData), 0o644); err != nil {
		t.Fatalf("WriteFile config returned error: %v", err)
	}

	config, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig returned error: %v", err)
	}
	if got, want := config.IntegrationBranches, []string{"heads/main", "upstream/main", "origin/stable"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("IntegrationBranches = %v, want %v", got, want)
	}
	if got, want := config.Ignore, []string{"origin/topic", "heads/tmp", "origin/wip"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Ignore = %v, want %v", got, want)
	}
}

func TestLoadConfigNormalizesLegacyVersionsBranchNames(t *testing.T) {
	dir := t.TempDir()
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatalf("Chdir cleanup returned error: %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir returned error: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, configFileName), []byte("versions: [remotes/upstream/main]\n"), 0o644); err != nil {
		t.Fatalf("WriteFile config returned error: %v", err)
	}

	config, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig returned error: %v", err)
	}
	if got, want := config.IntegrationBranches, []string{"upstream/main"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("IntegrationBranches = %v, want %v", got, want)
	}
}

func TestConfigToYAML(t *testing.T) {
	config := Config{
		IntegrationBranches: []string{"heads/main", "origin/stable"},
		Ignore:              []string{"heads/tmp", "origin/wip"},
		MaxCommits:          12,
	}

	got := config.toYAML()
	want := `integration-branches:
    - heads/main
    - origin/stable
ignore:
    - heads/tmp
    - origin/wip
max_commits: 12
`
	if got != want {
		t.Fatalf("toYAML() = %q, want %q", got, want)
	}
}

func TestConfigToYAMLOmitsEmptyIgnore(t *testing.T) {
	config := Config{
		IntegrationBranches: []string{"heads/main"},
		Ignore:              []string{},
		MaxCommits:          5,
	}

	got := config.toYAML()
	want := `integration-branches:
    - heads/main
max_commits: 5
`
	if got != want {
		t.Fatalf("toYAML() = %q, want %q", got, want)
	}
}

// writeFile is a small helper that creates parent directories and writes the
// given content to path, failing the test on any error.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) returned error: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) returned error: %v", path, err)
	}
}

func TestFindConfigFileCwdWalkWinsOverHomeAndXDG(t *testing.T) {
	base := t.TempDir()
	cwd := filepath.Join(base, "project", "sub")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	walkHit := filepath.Join(base, "project", configFileName)
	writeFile(t, walkHit, "")

	home := t.TempDir()
	xdg := t.TempDir()
	writeFile(t, filepath.Join(xdg, "git-wth", "config"), "")
	writeFile(t, filepath.Join(home, configFileName), "")

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: xdg})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != walkHit {
		t.Fatalf("got %q, want %q", got, walkHit)
	}
}

func TestFindConfigFileLegacyWtfRcInWalkWinsOverHomeAndXDG(t *testing.T) {
	base := t.TempDir()
	cwd := filepath.Join(base, "project")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	walkHit := filepath.Join(cwd, legacyConfigFileName)
	writeFile(t, walkHit, "")

	home := t.TempDir()
	xdg := t.TempDir()
	writeFile(t, filepath.Join(xdg, "git-wth", "config"), "")
	writeFile(t, filepath.Join(home, configFileName), "")

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: xdg})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != walkHit {
		t.Fatalf("got %q, want %q", got, walkHit)
	}
}

func TestFindConfigFileUsesXDGConfigHomeWhenSet(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	xdg := t.TempDir()
	want := filepath.Join(xdg, "git-wth", "config")
	writeFile(t, want, "")
	// A file under ~/.config should be ignored when XDG_CONFIG_HOME is set.
	writeFile(t, filepath.Join(home, ".config", "git-wth", "config"), "")

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: xdg})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindConfigFileDefaultsToDotConfigWhenXDGUnset(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	want := filepath.Join(home, ".config", "git-wth", "config")
	writeFile(t, want, "")

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: ""})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindConfigFileDiscoversLegacyWtfUnderXDG(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	xdg := t.TempDir()
	want := filepath.Join(xdg, "git-wtf", "config")
	writeFile(t, want, "")

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: xdg})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindConfigFileUsesHomeWthRcWhenNoXDG(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	want := filepath.Join(home, configFileName)
	writeFile(t, want, "")

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: ""})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindConfigFileUsesHomeWtfRcOnlyWhenNothingElse(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()
	want := filepath.Join(home, legacyConfigFileName)
	writeFile(t, want, "")

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: ""})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindConfigFileReturnsEmptyWhenNoConfigAnywhere(t *testing.T) {
	cwd := t.TempDir()
	home := t.TempDir()

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: home, xdgConfigHome: ""})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestFindConfigFileEmptyHomeDoesNotBreakDiscovery(t *testing.T) {
	cwd := t.TempDir()

	got, err := findConfigFileIn(configLookup{cwd: cwd, home: "", xdgConfigHome: ""})
	if err != nil {
		t.Fatalf("findConfigFileIn returned error: %v", err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}
