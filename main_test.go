package main

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/abatkin/git-wth/git"
)

func TestAheadBehindString(t *testing.T) {
	got := aheadBehindString([]string{"a", "b"}, []string{"c"})
	want := "2 commits ahead; 1 commit behind"
	if got != want {
		t.Fatalf("aheadBehindString = %q, want %q", got, want)
	}
}

func TestShowRelationsIntegrationLocalOnlyFeatureHasNoBehindCount(t *testing.T) {
	logCalls := []string{}
	app := &App{
		git: fakeGit{
			logs: map[string][]string{
				"heads/main..heads/topic": {"topic ahead"},
			},
			logCalls: &logCalls,
		},
		opts: Options{Short: true},
		config: Config{
			IntegrationBranches: []string{"heads/main"},
		},
	}
	main := &Branch{Name: "main", LocalBranch: "heads/main"}
	topic := &Branch{Name: "topic", LocalBranch: "heads/topic"}

	output := captureStdout(t, func() {
		if err := app.showRelations(main, map[string]*Branch{"main": main, "topic": topic}); err != nil {
			t.Fatalf("showRelations returned error: %v", err)
		}
	})

	if containsString(logCalls, "heads/topic..heads/topic") {
		t.Fatalf("Log calls included self-comparison: %v", logCalls)
	}
	if strings.Contains(output, "behind") {
		t.Fatalf("output contains behind count, want none:\n%s", output)
	}
}

func TestShowRelationsIntegrationRemoteOnlyFeatureUsesRemoteAheadCommits(t *testing.T) {
	logCalls := []string{}
	app := &App{
		git: fakeGit{
			logs: map[string][]string{
				"origin/main..origin/topic": {"remote ahead 1", "remote ahead 2"},
				"heads/main..origin/topic":  {"local ahead"},
			},
			logCalls: &logCalls,
		},
		opts: Options{Short: true},
		config: Config{
			IntegrationBranches: []string{"heads/main"},
		},
	}
	main := &Branch{Name: "main", LocalBranch: "heads/main", RemoteBranch: "origin/main"}
	topic := &Branch{Name: "topic", RemoteBranch: "origin/topic"}

	output := captureStdout(t, func() {
		if err := app.showRelations(main, map[string]*Branch{"main": main, "topic": topic}); err != nil {
			t.Fatalf("showRelations returned error: %v", err)
		}
	})

	if containsString(logCalls, "origin/topic..origin/topic") {
		t.Fatalf("Log calls included self-comparison: %v", logCalls)
	}
	if !strings.Contains(output, "2 commits ahead") {
		t.Fatalf("output = %q, want remote-ahead count", output)
	}
	if strings.Contains(output, "behind") {
		t.Fatalf("output contains behind count, want none:\n%s", output)
	}
}

func TestShowRelationsIntegrationLocalAndRemoteFeatureBehindUsesRemote(t *testing.T) {
	logCalls := []string{}
	app := &App{
		git: fakeGit{
			logs: map[string][]string{
				"heads/main..heads/topic":   {"topic ahead"},
				"heads/topic..origin/topic": {"topic behind"},
			},
			logCalls: &logCalls,
		},
		opts: Options{Short: true},
		config: Config{
			IntegrationBranches: []string{"heads/main"},
		},
	}
	main := &Branch{Name: "main", LocalBranch: "heads/main"}
	topic := &Branch{Name: "topic", LocalBranch: "heads/topic", RemoteBranch: "origin/topic"}

	output := captureStdout(t, func() {
		if err := app.showRelations(main, map[string]*Branch{"main": main, "topic": topic}); err != nil {
			t.Fatalf("showRelations returned error: %v", err)
		}
	})

	if !containsString(logCalls, "heads/topic..origin/topic") {
		t.Fatalf("Log calls = %v, want heads/topic..origin/topic", logCalls)
	}
	if containsString(logCalls, "heads/topic..heads/topic") {
		t.Fatalf("Log calls included self-comparison: %v", logCalls)
	}
	if !strings.Contains(output, "1 commit behind") {
		t.Fatalf("output = %q, want behind count", output)
	}
}

func TestShowRelationsIntegrationFeatureBranchesAreSortedByName(t *testing.T) {
	app := &App{
		git: fakeGit{
			logs: map[string][]string{
				"heads/main..heads/alpha": {"alpha ahead"},
				"heads/main..heads/beta":  {"beta ahead"},
				"heads/main..heads/zeta":  {"zeta ahead"},
			},
		},
		opts: Options{Short: true},
		config: Config{
			IntegrationBranches: []string{"heads/main"},
		},
	}
	main := &Branch{Name: "main", LocalBranch: "heads/main"}
	alpha := &Branch{Name: "alpha", LocalBranch: "heads/alpha"}
	beta := &Branch{Name: "beta", LocalBranch: "heads/beta"}
	zeta := &Branch{Name: "zeta", LocalBranch: "heads/zeta"}

	output := captureStdout(t, func() {
		if err := app.showRelations(main, map[string]*Branch{
			"zeta":  zeta,
			"main":  main,
			"beta":  beta,
			"alpha": alpha,
		}); err != nil {
			t.Fatalf("showRelations returned error: %v", err)
		}
	})

	assertSubstringsInOrder(t, output, " alpha ", " beta ", " zeta ")
}

func TestWantColorPrefersWthConfig(t *testing.T) {
	t.Setenv("NO_COLOR", "")

	app := &App{git: fakeGit{config: map[string]string{
		colorConfigKey:       "false",
		legacyColorConfigKey: "true",
	}}}
	if app.wantColor() {
		t.Fatal("wantColor returned true, want false from color.wth")
	}
}

func TestWantColorFallsBackToLegacyWtfConfig(t *testing.T) {
	t.Setenv("NO_COLOR", "")

	app := &App{git: fakeGit{config: map[string]string{
		legacyColorConfigKey: "true",
	}}}
	if !app.wantColor() {
		t.Fatal("wantColor returned false, want true from color.wtf")
	}
}

func TestIndexBranchesMapsRefsAndConfig(t *testing.T) {
	app := &App{
		git: fakeGit{
			configRegexp: map[string][]string{
				`^remote\..*\.url`: {
					"remote.origin.url https://example.invalid/origin.git",
					"remote.upstream.url https://example.invalid/upstream.git",
				},
				`^branch\.`: {
					"branch.main.remote origin",
					"branch.main.merge refs/heads/main",
					"branch.localdot.remote .",
					"branch.localdot.merge refs/heads/main",
					"branch.topic.remote upstream",
					"branch.topic.merge refs/heads/topic",
				},
			},
			refs: []git.Ref{
				{Name: "heads/main"},
				{Name: "heads/localdot"},
				{Name: "heads/topic"},
				{Name: "heads/HEAD"},
				{Name: "remotes/origin/main"},
				{Name: "remotes/origin/HEAD"},
				{Name: "remotes/upstream/main"},
				{Name: "remotes/upstream/topic"},
			},
		},
	}

	branches, err := app.indexBranches()
	if err != nil {
		t.Fatalf("indexBranches returned error: %v", err)
	}

	if _, ok := branches["HEAD"]; ok {
		t.Fatalf("branches contains HEAD ref: %#v", branches["HEAD"])
	}
	if got := branches["main"]; got == nil || got.LocalBranch != "heads/main" || got.RemoteBranch != "origin/main" || got.RemoteURL != "https://example.invalid/origin.git" {
		t.Fatalf("main branch = %#v, want local heads/main with origin/main", got)
	}
	if got := branches["localdot"]; got == nil || got.RemoteBranch != "main" {
		t.Fatalf("localdot branch = %#v, want remote branch from remote '.' mergepoint", got)
	}
	if got := branches["topic"]; got == nil || got.LocalBranch != "heads/topic" || got.RemoteBranch != "upstream/topic" || !got.Ignore {
		t.Fatalf("topic branch = %#v, want configured non-origin upstream/topic branch hidden without --all", got)
	}
	if got := branches["upstream/main"]; got == nil || got.RemoteBranch != "upstream/main" || !got.Ignore {
		t.Fatalf("upstream/main branch = %#v, want hidden non-origin remote branch", got)
	}
}

func TestIndexBranchesAllShowsNonOriginRemoteBranches(t *testing.T) {
	app := &App{
		git: fakeGit{
			configRegexp: map[string][]string{
				`^remote\..*\.url`: {"remote.upstream.url https://example.invalid/upstream.git"},
			},
			refs: []git.Ref{{Name: "remotes/upstream/main"}},
		},
		opts: Options{All: true},
	}

	branches, err := app.indexBranches()
	if err != nil {
		t.Fatalf("indexBranches returned error: %v", err)
	}
	if got := branches["upstream/main"]; got == nil || got.Ignore {
		t.Fatalf("upstream/main branch = %#v, want non-origin remote branch visible with --all", got)
	}
}

func TestShowBranchStates(t *testing.T) {
	tests := []struct {
		name    string
		branch  *Branch
		logs    map[string][]string
		want    []string
		wantNot []string
	}{
		{
			name:   "local only",
			branch: &Branch{Name: "topic", LocalBranch: "heads/topic"},
			want:   []string{"Local branch: topic"},
		},
		{
			name:   "remote only",
			branch: &Branch{Name: "topic", RemoteBranch: "origin/topic", RemoteURL: "origin-url"},
			want:   []string{"Remote branch: origin/topic (origin-url)"},
		},
		{
			name:   "in sync",
			branch: &Branch{Name: "main", LocalBranch: "heads/main", RemoteBranch: "origin/main", RemoteURL: "origin-url"},
			want:   []string{"in sync with remote", "in sync with local"},
		},
		{
			name:   "push needed",
			branch: &Branch{Name: "main", LocalBranch: "heads/main", RemoteBranch: "origin/main", RemoteURL: "origin-url"},
			logs:   map[string][]string{"origin/main..heads/main": {"local commit"}},
			want:   []string{"you should push", "local commit", "in sync with local"},
		},
		{
			name:   "pull needed",
			branch: &Branch{Name: "main", LocalBranch: "heads/main", RemoteBranch: "origin/main", RemoteURL: "origin-url"},
			logs:   map[string][]string{"heads/main..origin/main": {"remote commit"}},
			want:   []string{"in sync with remote", "you should merge", "remote commit"},
		},
		{
			name:   "diverged",
			branch: &Branch{Name: "main", LocalBranch: "heads/main", RemoteBranch: "origin/main", RemoteURL: "origin-url"},
			logs: map[string][]string{
				"origin/main..heads/main": {"local commit"},
				"heads/main..origin/main": {"remote commit"},
			},
			want: []string{"you should push after rebase / merge", "you should rebase / merge", "WARNING"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &App{
				git:    fakeGit{logs: tt.logs},
				config: Config{MaxCommits: 5},
			}
			output := captureStdout(t, func() {
				if err := app.show(tt.branch); err != nil {
					t.Fatalf("show returned error: %v", err)
				}
			})
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Fatalf("output missing %q:\n%s", want, output)
				}
			}
			for _, unwanted := range tt.wantNot {
				if strings.Contains(output, unwanted) {
					t.Fatalf("output contains %q:\n%s", unwanted, output)
				}
			}
		})
	}
}

func TestShowCommitsLimitsAndAllCommits(t *testing.T) {
	tests := []struct {
		name       string
		commits    []string
		maxCommits int
		allCommits bool
		want       []string
		wantNot    []string
	}{
		{name: "no commits", maxCommits: 5, want: []string{"  none"}},
		{name: "exact limit", commits: []string{"a", "b"}, maxCommits: 2, want: []string{"  a", "  b"}, wantNot: []string{"and"}},
		{name: "omitted commits", commits: []string{"a", "b", "c", "d"}, maxCommits: 2, want: []string{"  a", "  b", "... and 2 more"}, wantNot: []string{"  c"}},
		{name: "all commits", commits: []string{"a", "b", "c"}, maxCommits: 1, allCommits: true, want: []string{"  a", "  b", "  c"}, wantNot: []string{"and"}},
		{name: "avoids showing one omitted commit", commits: []string{"a", "b", "c"}, maxCommits: 2, want: []string{"  a", "... and 2 more"}, wantNot: []string{"  b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &App{opts: Options{AllCommits: tt.allCommits}, config: Config{MaxCommits: tt.maxCommits}}
			output := captureStdout(t, func() {
				app.showCommits(tt.commits, "  ")
			})
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Fatalf("output missing %q:\n%s", want, output)
				}
			}
			for _, unwanted := range tt.wantNot {
				if strings.Contains(output, unwanted) {
					t.Fatalf("output contains %q:\n%s", unwanted, output)
				}
			}
		})
	}
}

func TestRunTopLevelFlows(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		git     fakeGit
		want    []string
		wantErr string
	}{
		{name: "help", args: []string{"--help"}, want: []string{"Usage:"}},
		{name: "version", args: []string{"--version"}, want: []string{"git-wth "}},
		{name: "dump config", args: []string{"--dump-config"}, want: []string{"integration-branches:", "max_commits: 5"}},
		{name: "empty repository", git: fakeGit{}, want: []string{"Repository has no commits yet. No branches to display."}},
		{
			name:    "missing requested branch",
			args:    []string{"missing"},
			git:     fakeGit{refs: []git.Ref{{Name: "heads/main"}}},
			wantErr: `Error: can't find branch "missing"`,
		},
		{
			name: "default current branch with dirty notes and key",
			args: []string{"--key"},
			git: fakeGit{
				refs:     []git.Ref{{Name: "heads/main"}},
				head:     "heads/main",
				modified: true,
				staged:   true,
			},
			want: []string{"Local branch: main", "KEY:", "working directory contains modified files", "staging area contains staged but uncommitted files"},
		},
		{
			name: "explicit branch skips dirty notes",
			args: []string{"topic"},
			git: fakeGit{
				refs:     []git.Ref{{Name: "heads/topic"}},
				modified: true,
				staged:   true,
			},
			want: []string{"Local branch: topic"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateConfigDiscovery(t)
			output := captureStdout(t, func() {
				err := run(tt.args, tt.git)
				if tt.wantErr != "" {
					if err == nil || err.Error() != tt.wantErr {
						t.Fatalf("run returned error %v, want %q", err, tt.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("run returned error: %v", err)
				}
			})
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Fatalf("output missing %q:\n%s", want, output)
				}
			}
			if tt.name == "explicit branch skips dirty notes" && strings.Contains(output, "NOTE") {
				t.Fatalf("explicit branch output contains dirty note:\n%s", output)
			}
		})
	}
}

func TestRunExplicitBranches(t *testing.T) {
	isolateConfigDiscovery(t)
	fg := fakeGit{
		refs: []git.Ref{
			{Name: "heads/main"},
			{Name: "heads/topic"},
		},
	}

	output := captureStdout(t, func() {
		if err := run([]string{"main", "topic"}, fg); err != nil {
			t.Fatalf("run returned error: %v", err)
		}
	})

	assertSubstringsInOrder(t, output, "Local branch: main", "Local branch: topic")
}

func TestGetVersionUsesInjectedValues(t *testing.T) {
	oldVersion := Version
	oldBuildTime := BuildTime
	Version = "1.2.3"
	BuildTime = "2026-05-20T00:00:00Z"
	t.Cleanup(func() {
		Version = oldVersion
		BuildTime = oldBuildTime
	})

	got := getVersion()
	if !strings.Contains(got, "git-wth 1.2.3") || !strings.Contains(got, "built on 2026-05-20T00:00:00Z") {
		t.Fatalf("getVersion = %q, want injected version and build time", got)
	}
}

type fakeGit struct {
	config       map[string]string
	configRegexp map[string][]string
	logs         map[string][]string
	logCalls     *[]string
	refs         []git.Ref
	head         string
	modified     bool
	staged       bool
}

func (f fakeGit) Config(key string) (string, error) {
	return f.config[key], nil
}

func (f fakeGit) ConfigRegexp(pattern string) ([]string, error) {
	return f.configRegexp[pattern], nil
}

func (f fakeGit) Log(format string, revisionRange string) ([]string, error) {
	if f.logCalls != nil {
		*f.logCalls = append(*f.logCalls, revisionRange)
	}
	return f.logs[revisionRange], nil
}

func (f fakeGit) ShowRef() ([]git.Ref, error) {
	return f.refs, nil
}

func (f fakeGit) SymbolicRefHead() (string, error) {
	return f.head, nil
}

func (f fakeGit) HasModifiedFiles() (bool, error) {
	return f.modified, nil
}

func (f fakeGit) HasStagedChanges() (bool, error) {
	return f.staged, nil
}

func isolateConfigDiscovery(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd returned error: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir returned error: %v", err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	t.Cleanup(func() {
		if err := os.Chdir(oldWd); err != nil {
			t.Fatalf("Chdir cleanup returned error: %v", err)
		}
	})
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe returned error: %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() {
		os.Stdout = oldStdout
	})

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("Close writer returned error: %v", err)
	}
	os.Stdout = oldStdout
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll returned error: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("Close reader returned error: %v", err)
	}
	return string(out)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func assertSubstringsInOrder(t *testing.T, s string, substrings ...string) {
	t.Helper()
	previous := -1
	for _, substring := range substrings {
		index := strings.Index(s, substring)
		if index == -1 {
			t.Fatalf("output missing %q:\n%s", substring, s)
		}
		if index <= previous {
			t.Fatalf("output has %q out of order:\n%s", substring, s)
		}
		previous = index
	}
}
