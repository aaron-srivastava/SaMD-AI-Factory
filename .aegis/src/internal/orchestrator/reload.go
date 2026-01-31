package orchestrator

import "aegis/internal/system"

func Reload(opts Options, r system.Runner) error {
    if err := runErr(r, "docker", "build", "-t", "aegis-opencode:latest", ".aegis/src"); err != nil {
        return err
    }
    if err := restartContainer(opts, r); err != nil {
        return err
    }
    return attachTmux(opts, r)
}

func restartContainer(opts Options, r system.Runner) error {
    _, _ = r.Run("docker", "rm", "-f", containerName(opts.Session))
    return runContainer(opts, r)
}
