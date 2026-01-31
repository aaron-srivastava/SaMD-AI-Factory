package orchestrator

import (
    "errors"

    "aegis/internal/system"
)

var ErrNotFound = errors.New("not found")

func EnsureImage(r system.Runner) error {
    if _, err := r.Run("docker", "image", "inspect", "aegis-opencode:latest"); err != nil {
        return runErr(r, "docker", "build", "-t", "aegis-opencode:latest", ".aegis/src")
    }
    return nil
}

func runErr(r system.Runner, name string, args ...string) error {
    _, err := r.Run(name, args...)
    return err
}
