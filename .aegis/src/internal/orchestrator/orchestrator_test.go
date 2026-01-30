package orchestrator_test

import (
    "testing"

    "aegis/internal/orchestrator"
)

type fakeRunner struct {
    calls   []string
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
