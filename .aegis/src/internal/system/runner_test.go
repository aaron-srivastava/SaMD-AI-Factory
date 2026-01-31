package system_test

import (
    "testing"

    "aegis/internal/system"
)

type fakeRunner struct{}

func (fakeRunner) Run(name string, args ...string) (string, error) {
    return "", nil
}

func TestRunnerInterface(t *testing.T) {
    var _ system.Runner = fakeRunner{}
}
