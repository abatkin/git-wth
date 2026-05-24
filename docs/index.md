---
layout: default
title: git-wth — Git What The Heck
---

<div class="hero">
<div class="badge">git-wth &mdash; Git What The Heck</div>
<h1>See your repo's<br><span>branch state at a glance</span></h1>
<p class="subtitle">
A fast Go rewrite of <code>git-wtf</code>. Shows how branches relate to remotes and integration branches in a readable, color-coded summary.
</p>
<div class="hero-actions">
<a href="#install" class="btn btn-primary">Get started</a>
<a href="https://github.com/abatkin/git-wth" class="btn btn-secondary" target="_blank" rel="noopener">View on GitHub</a>
</div>
</div>

<div class="terminal-wrap">
<div class="terminal">
<div class="terminal-titlebar">
<div class="dot dot-red"></div>
<div class="dot dot-yellow"></div>
<div class="dot dot-green"></div>
<span class="terminal-filename">~/projects/myapp</span>
</div>
<div class="terminal-body">
<span class="term-line"><span class="term-prompt">$</span> <span class="term-cmd">git wth</span></span>
<span class="term-blank"></span>
<span class="term-line">Local branch: <span class="term-green">main</span></span>
<span class="term-line"><span class="term-green">[x]</span> in sync with remote</span>
<span class="term-blank"></span>
<span class="term-line">Feature branches:</span>
<span class="term-line"><span class="term-green">[x]</span> feature/auth <span class="term-grey">is merged in</span></span>
<span class="term-line"><span class="term-green">[x]</span> feature/dark-mode <span class="term-grey">is merged in</span></span>
<span class="term-line">[ ] feature/dashboard <span class="term-grey">is NOT merged in</span> <span class="term-yellow">(3 commits ahead)</span></span>
<span class="term-line"><span class="term-grey">    a4f9c12 Add dashboard layout</span></span>
<span class="term-line"><span class="term-grey">    b8e3d77 Add chart components</span></span>
<span class="term-line"><span class="term-grey">    c1209ab Wire up data fetching</span></span>
<span class="term-line"><span class="term-cyan">{ }</span> feature/experimental <span class="term-grey">is NOT merged in</span> <span class="term-yellow">(1 commit ahead)</span></span>
<span class="term-line"><span class="term-grey">    f3301e5 Prototype new recommendation engine</span></span>
<span class="term-blank"></span>
<span class="term-line">Integration branches:</span>
<span class="term-line"><span class="term-green">[x]</span> merged into main</span>
<span class="term-line">[ ] NOT merged into develop <span class="term-yellow">(2 commits ahead)</span></span>
</div>
</div>
</div>

<section id="features">
<h2>What it shows you</h2>
<div class="features">
<div class="feature-card">
<div class="icon">&#x1F4E1;</div>
<h3>Remote sync status</h3>
<p>See at a glance whether your branch is ahead, behind, or in sync with its remote tracking branch.</p>
</div>
<div class="feature-card">
<div class="icon">&#x1F333;</div>
<h3>Feature branches</h3>
<p>Shows which feature branches are merged into the current branch and which still have outstanding commits.</p>
</div>
<div class="feature-card">
<div class="icon">&#x1F500;</div>
<h3>Integration branches</h3>
<p>Reports whether the current branch has been merged into integration branches like <code>main</code> or <code>develop</code>.</p>
</div>
<div class="feature-card">
<div class="icon">&#x1F3A8;</div>
<h3>Color-coded output</h3>
<p>Green for good, uncolored for action needed. Respects <code>NO_COLOR</code> and terminal detection.</p>
</div>
</div>
</section>

<section id="install" markdown="1">

## Installation

<div class="install-block">
<div class="label">Go install</div>
<code>go install github.com/abatkin/git-wth@latest</code>
</div>

<div class="install-block">
<div class="label">Build from source</div>
<code>git clone https://github.com/abatkin/git-wth.git<br>
cd git-wth<br>
go build -o git-wth .<br>
mv git-wth /usr/local/bin/git-wth</code>
</div>

Once the binary is on your `$PATH` as `git-wth`, Git picks it up automatically as `git wth`.

Requires **Go 1.21+** to build from source. No runtime dependencies.

</section>

<section id="options" markdown="1">

## Options

Run `git wth [branch...]` to inspect one or more branches. Defaults to the current branch.

| Flag | Long form | Description |
|------|-----------|-------------|
| `-l` | `--long` | Include author info and date for each commit |
| `-a` | `--all` | Show branches across all remotes, not just `origin` |
| `-A` | `--all-commits` | Show all commits, not just the configured maximum |
| `-s` | `--short` | Do not show individual commits |
| `-k` | `--key` | Show the output key explaining bracket notation |
| `-r` | `--relations` | Show relation to feature and integration branches |
| `-h` | `--help` | Show usage and exit |
|      | `--version` | Print the version and exit |
|      | `--dump-config` | Print the current configuration as YAML |

Short flags can be combined: `-lk` is equivalent to `-l -k`. A bare `--` ends option parsing; anything after is treated as a branch name.

</section>

<section id="config" markdown="1">

## Configuration

Bootstrap a config file with:

<div class="install-block">
<code>git wth --dump-config &gt; .git-wthrc</code>
</div>

The config file is YAML. `git-wth` searches for it walking up from the current directory, then in `$XDG_CONFIG_HOME/git-wth/config`, then `~/.git-wthrc`.

```yaml
# .git-wthrc
integration-branches:
  - heads/main
  - heads/develop
ignore:
  - heads/scratch
max_commits: 5
```

Local branches must be prefixed with `heads/`. Remote branches use `remotes/<remote>/<branch>`. The tool also reads legacy `.git-wtfrc` files for drop-in compatibility with `git-wtf`.

</section>

<section id="key" markdown="1">

## Output key

| Symbol | Meaning |
|--------|---------|
| `[ ]` | Branch exists locally and remotely |
| `( )` | Branch exists only locally |
| `{ }` | Branch exists only on a remote |
| `[x]` | Merged (locally and remotely) |
| `[~]` | Merged locally only |
| (space) | Not merged |

</section>
