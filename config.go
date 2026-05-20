package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	configFileName        = ".git-wthrc"
	legacyConfigFileName  = ".git-wtfrc"
	colorConfigKey        = "color.wth"
	legacyColorConfigKey  = "color.wtf"
	defaultColorConfigKey = "color.ui"
)

type Config struct {
	IntegrationBranches []string
	Ignore              []string
	MaxCommits          int
}

type configYAML struct {
	IntegrationBranches *branchList `yaml:"integration-branches"`
	Versions            *branchList `yaml:"versions"`
	Ignore              *branchList `yaml:"ignore"`
	MaxCommits          *int        `yaml:"max_commits"`
}

type branchList []string

func defaultConfig() Config {
	return Config{
		IntegrationBranches: []string{"heads/main", "heads/master", "heads/next", "heads/edge"},
		Ignore:              []string{},
		MaxCommits:          5,
	}
}

func loadConfig() (Config, error) {
	config := defaultConfig()
	path, err := findConfigFile()
	if err != nil || path == "" {
		return config, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return config, err
	}
	parsed, err := parseConfigYAML(data)
	if err != nil {
		return config, err
	}
	if parsed.IntegrationBranches != nil {
		config.IntegrationBranches = normalizeConfigBranchNames(*parsed.IntegrationBranches)
	} else if parsed.Versions != nil {
		config.IntegrationBranches = normalizeConfigBranchNames(*parsed.Versions)
	}
	if parsed.Ignore != nil {
		config.Ignore = normalizeConfigBranchNames(*parsed.Ignore)
	}
	if parsed.MaxCommits != nil {
		config.MaxCommits = *parsed.MaxCommits
	}
	return config, nil
}

func normalizeConfigBranchNames(branches []string) []string {
	normalized := make([]string, 0, len(branches))
	for _, branch := range branches {
		normalized = append(normalized, normalizeConfigBranchName(branch))
	}
	return normalized
}

func normalizeConfigBranchName(branch string) string {
	return strings.TrimPrefix(branch, "remotes/")
}

// configLookup captures the inputs needed to discover a config file.
// Keeping these as fields (instead of reading os.Getwd / os.UserHomeDir /
// $XDG_CONFIG_HOME inside findConfigFile) lets tests drive discovery by
// pointing at temp directories.
type configLookup struct {
	cwd           string
	home          string
	xdgConfigHome string
}

func findConfigFile() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	home, _ := os.UserHomeDir()
	return findConfigFileIn(configLookup{
		cwd:           cwd,
		home:          home,
		xdgConfigHome: os.Getenv("XDG_CONFIG_HOME"),
	})
}

// findConfigFileIn resolves the first existing config file using this order:
//  1. Walk up from cwd to /, checking configFileName then legacyConfigFileName.
//  2. XDG config dir: $XDG_CONFIG_HOME/git-wth/config (or ~/.config/git-wth/config),
//     then the legacy git-wtf/config in the same directory.
//  3. Home dotfiles: ~/.git-wthrc, then ~/.git-wtfrc.
//
// If home is empty, steps 2 and 3 are silently skipped.
func findConfigFileIn(lookup configLookup) (string, error) {
	path, err := findFileInWalk(lookup.cwd, configFileName)
	if err != nil || path != "" {
		return path, err
	}
	path, err = findFileInWalk(lookup.cwd, legacyConfigFileName)
	if err != nil || path != "" {
		return path, err
	}

	if lookup.home == "" {
		return "", nil
	}

	xdgDir := lookup.xdgConfigHome
	if xdgDir == "" {
		xdgDir = filepath.Join(lookup.home, ".config")
	}
	for _, candidate := range []string{
		filepath.Join(xdgDir, "git-wth", "config"),
		filepath.Join(xdgDir, "git-wtf", "config"),
		filepath.Join(lookup.home, configFileName),
		filepath.Join(lookup.home, legacyConfigFileName),
	} {
		found, err := statExisting(candidate)
		if err != nil {
			return "", err
		}
		if found {
			return candidate, nil
		}
	}
	return "", nil
}

func findFileInWalk(startDir, name string) (string, error) {
	if startDir == "" {
		return "", nil
	}
	dir := startDir
	for {
		candidate := filepath.Join(dir, name)
		found, err := statExisting(candidate)
		if err != nil {
			return "", err
		}
		if found {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

func statExisting(path string) (bool, error) {
	if _, err := os.Stat(path); err == nil {
		return true, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	return false, nil
}

func parseConfigYAML(data []byte) (configYAML, error) {
	var parsed configYAML
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return configYAML{}, err
	}
	return parsed, nil
}

func (l *branchList) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		if value.Tag == "!!null" || value.Value == "" {
			*l = branchList{}
			return nil
		}
		*l = branchList{value.Value}
		return nil
	}
	var branches []string
	if err := value.Decode(&branches); err != nil {
		return err
	}
	*l = branches
	return nil
}

type configExport struct {
	IntegrationBranches []string `yaml:"integration-branches"`
	Ignore              []string `yaml:"ignore,omitempty"`
	MaxCommits          int      `yaml:"max_commits"`
}

func (c Config) toYAML() string {
	export := configExport{
		IntegrationBranches: c.IntegrationBranches,
		Ignore:              c.Ignore,
		MaxCommits:          c.MaxCommits,
	}
	data, err := yaml.Marshal(export)
	if err != nil {
		panic(err)
	}
	return string(data)
}
