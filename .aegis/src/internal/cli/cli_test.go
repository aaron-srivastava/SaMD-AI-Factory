package cli_test

import (
    "bytes"
    "os"
    "path/filepath"
    "testing"

    "aegis/internal/cli"
)

type fakeEnv struct{}

func (fakeEnv) Getenv(key string) string { return "" }

type fakeRunner struct {
    calls int
}

func (f *fakeRunner) Run(name string, args ...string) (string, error) {
    f.calls++
    return "", nil
}

func TestRun_UnknownCommand_ShowsUsage(t *testing.T) {
    var out bytes.Buffer
    err := cli.Run([]string{"aegis", "nope"}, fakeEnv{}, &fakeRunner{}, &out)
    if err == nil {
        t.Fatalf("expected error for unknown command")
    }
    if got := out.String(); got == "" {
        t.Fatalf("expected usage output")
    }
}

func TestRun_OpenInvokesRunner(t *testing.T) {
    dir := t.TempDir()
    root := filepath.Join(dir, "repo")
    if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
        t.Fatal(err)
    }
    if err := os.Chdir(root); err != nil {
        t.Fatal(err)
    }

    var out bytes.Buffer
    r := &fakeRunner{}
    err := cli.Run([]string{"aegis", "open"}, fakeEnv{}, r, &out)
    if err != nil {
        t.Fatal(err)
    }
    if r.calls == 0 {
        t.Fatalf("expected runner to be invoked")
    }
}
