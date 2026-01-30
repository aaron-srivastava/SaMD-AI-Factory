# Aegis Open Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Implement `aegis open` and `aegis reload` using a Docker-backed Opencode server and tmux orchestration, with code living under `.aegis/src/`.

**Architecture:** A small Go CLI in `.aegis/src/cmd/aegis` calls internal packages for repo resolution, port allocation, docker + tmux orchestration, and command execution. We use an injectable command runner for testability and keep v0 behavior deterministic.

**Tech Stack:** Go (standard library), Docker CLI, tmux, opencode CLI

---

### Task 1: Initialize `.aegis/src/` Go module and CLI skeleton

**Files:**
- Create: `.aegis/src/go.mod`
- Create: `.aegis/src/cmd/aegis/main.go`
- Create: `.aegis/src/internal/cli/cli.go`
- Test: `.aegis/src/internal/cli/cli_test.go`

**Step 1: Write the failing test**

```go
package cli_test

import (
    "bytes"
    "testing"

    "aegis/internal/cli"
)

type fakeEnv struct{}

func (fakeEnv) Getenv(key string) string { return "" }

type fakeRunner struct{}

func (fakeRunner) Run(name string, args ...string) (string, error) {
    return "", nil
}

func TestRun_UnknownCommand_ShowsUsage(t *testing.T) {
    var out bytes.Buffer
    err := cli.Run([]string{"aegis", "nope"}, fakeEnv{}, fakeRunner{}, &out)
    if err == nil {
        t.Fatalf("expected error for unknown command")
    }
    if got := out.String(); got == "" {
        t.Fatalf("expected usage output")
    }
}
```

**Step 2: Run test to verify it fails**

Run: `cd .aegis/src && go test ./internal/cli -v`
Expected: FAIL with “package not found” or missing symbols.

**Step 3: Write minimal implementation**

```go
package cli

import (
    "fmt"
    "io"
)

type Env interface {
    Getenv(key string) string
}

type Runner interface {
    Run(name string, args ...string) (string, error)
}

func Run(args []string, env Env, runner Runner, out io.Writer) error {
    if len(args) < 2 {
        fmt.Fprintln(out, usage())
        return fmt.Errorf("missing command")
    }
    switch args[1] {
    case "open", "reload":
        return nil
    default:
        fmt.Fprintln(out, usage())
        return fmt.Errorf("unknown command")
    }
}

func usage() string {
    return "Usage: aegis open|reload"
}
```

**Step 4: Run test to verify it passes**

Run: `cd .aegis/src && go test ./internal/cli -v`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/go.mod .aegis/src/cmd/aegis/main.go .aegis/src/internal/cli/cli.go .aegis/src/internal/cli/cli_test.go
git commit -m "feat(aegis): add cli skeleton"
```

---

### Task 2: Repo root resolution + session naming

**Files:**
- Create: `.aegis/src/internal/workspace/resolve.go`
- Test: `.aegis/src/internal/workspace/resolve_test.go`

**Step 1: Write the failing test**

```go
package workspace_test

import (
    "os"
    "path/filepath"
    "testing"

    "aegis/internal/workspace"
)

func TestResolveRepoRoot_FindsGit(t *testing.T) {
    dir := t.TempDir()
    root := filepath.Join(dir, "repo")
    sub := filepath.Join(root, "sub")
    if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
        t.Fatal(err)
    }
    if err := os.MkdirAll(sub, 0o755); err != nil {
        t.Fatal(err)
    }
    got, err := workspace.ResolveRepoRoot(sub)
    if err != nil {
        t.Fatal(err)
    }
    if got != root {
        t.Fatalf("expected %s, got %s", root, got)
    }
}

func TestResolveRepoRoot_FallbackToCwd(t *testing.T) {
    dir := t.TempDir()
    got, err := workspace.ResolveRepoRoot(dir)
    if err != nil {
        t.Fatal(err)
    }
    if got != dir {
        t.Fatalf("expected %s, got %s", dir, got)
    }
}

func TestSessionName_FromRepoRoot(t *testing.T) {
    name := workspace.SessionName("/tmp/my-repo")
    if name != "aegis-my-repo" {
        t.Fatalf("unexpected session name: %s", name)
    }
}
```

**Step 2: Run test to verify it fails**

Run: `cd .aegis/src && go test ./internal/workspace -v`
Expected: FAIL with missing package/symbols.

**Step 3: Write minimal implementation**

```go
package workspace

import (
    "os"
    "path/filepath"
)

func ResolveRepoRoot(start string) (string, error) {
    cur := start
    for {
        if _, err := os.Stat(filepath.Join(cur, ".git")); err == nil {
            return cur, nil
        }
        parent := filepath.Dir(cur)
        if parent == cur {
            return start, nil
        }
        cur = parent
    }
}

func SessionName(root string) string {
    base := filepath.Base(root)
    return "aegis-" + base
}
```

**Step 4: Run test to verify it passes**

Run: `cd .aegis/src && go test ./internal/workspace -v`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/internal/workspace/resolve.go .aegis/src/internal/workspace/resolve_test.go
git commit -m "feat(aegis): add workspace resolution"
```

---

### Task 3: Port allocation helper

**Files:**
- Create: `.aegis/src/internal/netutil/port.go`
- Test: `.aegis/src/internal/netutil/port_test.go`

**Step 1: Write the failing test**

```go
package netutil_test

import (
    "net"
    "testing"

    "aegis/internal/netutil"
)

func TestFindFreePort_SkipsInUse(t *testing.T) {
    ln, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    defer ln.Close()

    addr := ln.Addr().(*net.TCPAddr)
    base := addr.Port

    got, err := netutil.FindFreePort(base)
    if err != nil {
        t.Fatal(err)
    }
    if got == base {
        t.Fatalf("expected port != %d", base)
    }
}
```

**Step 2: Run test to verify it fails**

Run: `cd .aegis/src && go test ./internal/netutil -v`
Expected: FAIL

**Step 3: Write minimal implementation**

```go
package netutil

import (
    "fmt"
    "net"
)

func FindFreePort(base int) (int, error) {
    for p := base; p < base+1000; p++ {
        ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
        if err == nil {
            _ = ln.Close()
            return p, nil
        }
    }
    return 0, fmt.Errorf("no free port found")
}
```

**Step 4: Run test to verify it passes**

Run: `cd .aegis/src && go test ./internal/netutil -v`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/internal/netutil/port.go .aegis/src/internal/netutil/port_test.go
git commit -m "feat(aegis): add free port allocation"
```

---

### Task 4: Command runner + docker/tmux primitives

**Files:**
- Create: `.aegis/src/internal/system/runner.go`
- Create: `.aegis/src/internal/system/runner_test.go`
- Create: `.aegis/src/internal/orchestrator/orchestrator.go`
- Test: `.aegis/src/internal/orchestrator/orchestrator_test.go`

**Step 1: Write the failing test**

```go
package orchestrator_test

import (
    "testing"

    "aegis/internal/orchestrator"
)

type fakeRunner struct {
    calls []string
    outputs map[string]error
}

func (f *fakeRunner) Run(name string, args ...string) (string, error) {
    call := name + " " + join(args)
    f.calls = append(f.calls, call)
    return "", f.outputs[call]
}

func join(args []string) string {
    out := ""
    for i, a := range args {
        if i > 0 {
            out += " "
        }
        out += a
    }
    return out
}

func TestEnsureImageBuildsWhenMissing(t *testing.T) {
    f := &fakeRunner{outputs: map[string]error{
        "docker image inspect aegis-opencode:latest": errFail(),
        "docker build -t aegis-opencode:latest .aegis/src": nil,
    }}

    err := orchestrator.EnsureImage(f)
    if err != nil {
        t.Fatal(err)
    }
}

func errFail() error { return orchestrator.ErrNotFound }
```

**Step 2: Run test to verify it fails**

Run: `cd .aegis/src && go test ./internal/orchestrator -v`
Expected: FAIL

**Step 3: Write minimal implementation**

```go
package orchestrator

import (
    "errors"

    "aegis/internal/system"
)

var ErrNotFound = errors.New("not found")

func EnsureImage(r system.Runner) error {
    if _, err := r.Run("docker", "image", "inspect", "aegis-opencode:latest"); err != nil {
        if err != ErrNotFound {
            return r.Run("docker", "build", "-t", "aegis-opencode:latest", ".aegis/src")
        }
        return r.Run("docker", "build", "-t", "aegis-opencode:latest", ".aegis/src")
    }
    return nil
}
```

**Step 4: Run test to verify it passes**

Run: `cd .aegis/src && go test ./internal/orchestrator -v`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/internal/system/runner.go .aegis/src/internal/system/runner_test.go .aegis/src/internal/orchestrator/orchestrator.go .aegis/src/internal/orchestrator/orchestrator_test.go
git commit -m "feat(aegis): add command runner and image ensure"
```

---

### Task 5: Implement open + reload flows

**Files:**
- Modify: `.aegis/src/internal/cli/cli.go`
- Create: `.aegis/src/internal/orchestrator/open.go`
- Create: `.aegis/src/internal/orchestrator/reload.go`
- Test: `.aegis/src/internal/orchestrator/open_test.go`
- Test: `.aegis/src/internal/orchestrator/reload_test.go`

**Step 1: Write the failing test**

```go
package orchestrator_test

import (
    "testing"

    "aegis/internal/orchestrator"
)

func TestOpen_CallsDockerAndTmux(t *testing.T) {
    f := &fakeRunner{outputs: map[string]error{}}
    err := orchestrator.Open(orchestrator.Options{Root: "/tmp/repo", Session: "aegis-repo", HostPort: 42001}, f)
    if err != nil {
        t.Fatal(err)
    }
    if len(f.calls) == 0 {
        t.Fatalf("expected docker/tmux calls")
    }
}
```

**Step 2: Run test to verify it fails**

Run: `cd .aegis/src && go test ./internal/orchestrator -v`
Expected: FAIL

**Step 3: Write minimal implementation**

```go
package orchestrator

import (
    "fmt"

    "aegis/internal/system"
)

type Options struct {
    Root     string
    Session  string
    HostPort int
}

func Open(opts Options, r system.Runner) error {
    if err := EnsureImage(r); err != nil {
        return err
    }
    if err := runContainer(opts, r); err != nil {
        return err
    }
    return attachTmux(opts, r)
}

func Reload(opts Options, r system.Runner) error {
    if err := r.Run("docker", "build", "-t", "aegis-opencode:latest", ".aegis/src"); err != nil {
        return err
    }
    if err := restartContainer(opts, r); err != nil {
        return err
    }
    return attachTmux(opts, r)
}

func runContainer(opts Options, r system.Runner) error {
    return r.Run("docker", "run", "-d",
        "--name", containerName(opts.Session),
        "-p", fmt.Sprintf("%d:3000", opts.HostPort),
        "-v", fmt.Sprintf("%s:/workspace", opts.Root),
        "aegis-opencode:latest",
        "opencode", "serve", "--hostname", "0.0.0.0", "--port", "3000",
    )
}

func restartContainer(opts Options, r system.Runner) error {
    _ = r.Run("docker", "rm", "-f", containerName(opts.Session))
    return runContainer(opts, r)
}

func containerName(session string) string {
    return session
}

func attachTmux(opts Options, r system.Runner) error {
    _ = r.Run("tmux", "new-session", "-d", "-s", opts.Session, "-c", opts.Root)
    _ = r.Run("tmux", "send-keys", "-t", opts.Session,
        fmt.Sprintf("opencode attach http://127.0.0.1:%d", opts.HostPort),
        "C-m",
    )
    return r.Run("tmux", "attach", "-t", opts.Session)
}
```

**Step 4: Run test to verify it passes**

Run: `cd .aegis/src && go test ./internal/orchestrator -v`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/internal/orchestrator/open.go .aegis/src/internal/orchestrator/reload.go .aegis/src/internal/orchestrator/open_test.go .aegis/src/internal/orchestrator/reload_test.go .aegis/src/internal/cli/cli.go
git commit -m "feat(aegis): add open and reload flows"
```

---

### Task 6: Wire CLI to orchestrator and env/runner

**Files:**
- Modify: `.aegis/src/cmd/aegis/main.go`
- Modify: `.aegis/src/internal/cli/cli.go`
- Create: `.aegis/src/internal/system/osenv.go`
- Create: `.aegis/src/internal/system/runner_os.go`
- Test: `.aegis/src/internal/cli/cli_test.go`

**Step 1: Write the failing test**

```go
func TestRun_OpenCallsOrchestrator(t *testing.T) {
    // Use fake runner to ensure no panics and output exists.
    // Expect error because orchestrator will attempt to run docker/tmux.
}
```

**Step 2: Run test to verify it fails**

Run: `cd .aegis/src && go test ./internal/cli -v`
Expected: FAIL

**Step 3: Write minimal implementation**

```go
package system

type OSEnv struct{}

func (OSEnv) Getenv(key string) string { return os.Getenv(key) }
```

```go
package system

type OSRunner struct{}

func (OSRunner) Run(name string, args ...string) (string, error) {
    cmd := exec.Command(name, args...)
    out, err := cmd.CombinedOutput()
    return string(out), err
}
```

In `cli.Run`, resolve repo root, session, port, then call orchestrator.Open/Reload.

**Step 4: Run test to verify it passes**

Run: `cd .aegis/src && go test ./internal/cli -v`
Expected: PASS

**Step 5: Commit**

```bash
git add .aegis/src/cmd/aegis/main.go .aegis/src/internal/cli/cli.go .aegis/src/internal/system/osenv.go .aegis/src/internal/system/runner_os.go .aegis/src/internal/cli/cli_test.go
git commit -m "feat(aegis): wire cli to orchestrator"
```

---

### Task 7: Dockerfile + .dockerignore

**Files:**
- Create: `.aegis/src/Dockerfile`
- Create: `.aegis/src/.dockerignore`

**Step 1: Write minimal Dockerfile**

```dockerfile
FROM ghcr.io/opencode-ai/opencode:latest
WORKDIR /workspace
EXPOSE 3000
ENTRYPOINT ["opencode", "serve", "--hostname", "0.0.0.0", "--port", "3000"]
```

**Step 2: Add `.dockerignore`**

```text
.git
.worktrees
**/node_modules
**/.DS_Store
```

**Step 3: Commit**

```bash
git add .aegis/src/Dockerfile .aegis/src/.dockerignore
git commit -m "feat(aegis): add opencode docker image"
```

---

### Task 8: End-to-end test stub + usage docs

**Files:**
- Create: `.aegis/src/README.md`

**Step 1: Write minimal usage README**

```markdown
# Aegis

## Commands
- `aegis open` — start or attach to a repo workspace
- `aegis reload` — rebuild image + restart container + reattach

## Requirements
- Docker
- tmux
- opencode CLI on host (for `opencode attach`)
```

**Step 2: Commit**

```bash
git add .aegis/src/README.md
git commit -m "docs(aegis): add src readme"
```

---

**Plan complete and saved to `docs/plans/2026-01-28-aegis-open-implementation.md`. Two execution options:**

**1. Subagent-Driven (this session)** - I dispatch fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** - Open new session with executing-plans, batch execution with checkpoints

**Which approach?**
