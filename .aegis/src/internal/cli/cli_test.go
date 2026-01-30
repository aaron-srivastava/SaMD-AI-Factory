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
