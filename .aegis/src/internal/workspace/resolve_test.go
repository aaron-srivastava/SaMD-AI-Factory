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
