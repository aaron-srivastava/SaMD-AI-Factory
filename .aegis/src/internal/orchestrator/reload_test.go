package orchestrator_test

import (
    "testing"

    "aegis/internal/orchestrator"
)

func TestReload_RebuildsImage(t *testing.T) {
    f := &fakeRunner{outputs: map[string]error{}}
    err := orchestrator.Reload(orchestrator.Options{Root: "/tmp/repo", Session: "aegis-repo", HostPort: 42001}, f)
    if err != nil {
        t.Fatal(err)
    }
    if len(f.calls) == 0 {
        t.Fatalf("expected docker/tmux calls")
    }
}
