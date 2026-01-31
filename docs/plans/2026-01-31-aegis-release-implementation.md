# Aegis Release + Homebrew Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add GoReleaser-based release automation and in-repo Homebrew tap (main + branch formulas) for installing `aegis` like a standard CLI tool.

**Architecture:** GoReleaser runs from `.aegis/src/` (the Go module root), builds the `aegis` binary, publishes GitHub Releases, and updates Homebrew formula files under `homebrew/Formula/` in this repo. Branch releases use branch-specific formulas.

**Tech Stack:** Go, GoReleaser, GitHub Releases, Homebrew

---

### Task 1: Create Homebrew tap structure + base formula

**Files:**
- Create: `homebrew/Formula/aegis.rb`

**Step 1: Write the failing test**

```bash
# We'll use a lightweight structural check instead of a unit test
# Fail if formula file is missing
[ -f homebrew/Formula/aegis.rb ] || exit 1
```

**Step 2: Run test to verify it fails**

Run: `test -f homebrew/Formula/aegis.rb`
Expected: FAIL (exit 1)

**Step 3: Write minimal implementation**

```ruby
class Aegis < Formula
  desc "Medical device agent orchestration CLI"
  homepage "https://github.com/SaMD-AI-Factory/SaMD-AI-Factory"
  url "https://github.com/SaMD-AI-Factory/SaMD-AI-Factory/releases/download/v0.0.0/aegis_0.0.0_darwin_amd64.tar.gz"
  sha256 "REPLACE_ME"
  version "0.0.0"

  def install
    bin.install "aegis"
  end
end
```

**Step 4: Run test to verify it passes**

Run: `test -f homebrew/Formula/aegis.rb`
Expected: PASS (exit 0)

**Step 5: Commit**

```bash
git add homebrew/Formula/aegis.rb
git commit -m "feat(release): add homebrew formula skeleton"
```

---

### Task 2: Add GoReleaser config (main releases)

**Files:**
- Create: `.aegis/src/.goreleaser.yaml`

**Step 1: Write the failing test**

```bash
# Fail if GoReleaser config missing
[ -f .aegis/src/.goreleaser.yaml ] || exit 1
```

**Step 2: Run test to verify it fails**

Run: `test -f .aegis/src/.goreleaser.yaml`
Expected: FAIL

**Step 3: Write minimal implementation**

```yaml
project_name: aegis

builds:
  - id: aegis
    main: ./cmd/aegis
    binary: aegis
    env:
      - CGO_ENABLED=0
    goos:
      - darwin
      - linux
    goarch:
      - amd64
      - arm64

archives:
  - id: default
    builds:
      - aegis
    name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"

brews:
  - name: aegis
    homepage: https://github.com/SaMD-AI-Factory/SaMD-AI-Factory
    description: Medical device agent orchestration CLI
    folder: homebrew/Formula
    tap:
      owner: SaMD-AI-Factory
      name: SaMD-AI-Factory
    install: |
      bin.install "aegis"
```

**Step 4: Run test to verify it passes**

Run: `test -f .aegis/src/.goreleaser.yaml`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/.goreleaser.yaml
git commit -m "feat(release): add goreleaser config"
```

---

### Task 3: Add branch pre-release formula template

**Files:**
- Create: `homebrew/Formula/aegis@branch.rb`

**Step 1: Write the failing test**

```bash
[ -f homebrew/Formula/aegis@branch.rb ] || exit 1
```

**Step 2: Run test to verify it fails**

Run: `test -f homebrew/Formula/aegis@branch.rb`
Expected: FAIL

**Step 3: Write minimal implementation**

```ruby
class AegisATBranch < Formula
  desc "Medical device agent orchestration CLI (branch prerelease)"
  homepage "https://github.com/SaMD-AI-Factory/SaMD-AI-Factory"
  url "https://github.com/SaMD-AI-Factory/SaMD-AI-Factory/releases/download/v0.0.0-branch/aegis_0.0.0-branch_darwin_amd64.tar.gz"
  sha256 "REPLACE_ME"
  version "0.0.0-branch"

  def install
    bin.install "aegis"
  end
end
```

**Step 4: Run test to verify it passes**

Run: `test -f homebrew/Formula/aegis@branch.rb`
Expected: PASS

**Step 5: Commit**

```bash
git add homebrew/Formula/aegis@branch.rb
git commit -m "feat(release): add branch formula template"
```

---

### Task 4: Add release workflow notes (manual for now)

**Files:**
- Create: `.aegis/src/RELEASING.md`

**Step 1: Write the failing test**

```bash
[ -f .aegis/src/RELEASING.md ] || exit 1
```

**Step 2: Run test to verify it fails**

Run: `test -f .aegis/src/RELEASING.md`
Expected: FAIL

**Step 3: Write minimal implementation**

```markdown
# Releasing Aegis

## Main Release
1. Tag main: `git tag vX.Y.Z`
2. Push tag: `git push origin vX.Y.Z`
3. Run GoReleaser from `.aegis/src/`:
   - `goreleaser release --clean`

## Branch Pre-Release
1. Create a pre-release tag: `v0.0.0-<branch>+<shortsha>`
2. Update `homebrew/Formula/aegis@<branch>.rb` if needed
3. Run GoReleaser snapshot or release with tag
```

**Step 4: Run test to verify it passes**

Run: `test -f .aegis/src/RELEASING.md`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/RELEASING.md
git commit -m "docs(release): add releasing notes"
```

---

**Plan complete and saved to `docs/plans/2026-01-31-aegis-release-implementation.md`. Two execution options:**

**1. Subagent-Driven (this session)** - I dispatch fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** - Open new session with executing-plans, batch execution with checkpoints

**Which approach?**
