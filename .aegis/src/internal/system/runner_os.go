package system

import "os/exec"

type OSRunner struct{}

func (OSRunner) Run(name string, args ...string) (string, error) {
    cmd := exec.Command(name, args...)
    out, err := cmd.CombinedOutput()
    return string(out), err
}
