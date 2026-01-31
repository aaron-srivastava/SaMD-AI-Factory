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

func runContainer(opts Options, r system.Runner) error {
    _, err := r.Run("docker", "run", "-d",
        "--name", containerName(opts.Session),
        "-p", fmt.Sprintf("%d:3000", opts.HostPort),
        "-v", fmt.Sprintf("%s:/workspace", opts.Root),
        "aegis-opencode:latest",
        "opencode", "serve", "--hostname", "0.0.0.0", "--port", "3000",
    )
    return err
}

func containerName(session string) string {
    return session
}

func attachTmux(opts Options, r system.Runner) error {
    _, _ = r.Run("tmux", "new-session", "-d", "-s", opts.Session, "-c", opts.Root)
    _, _ = r.Run("tmux", "send-keys", "-t", opts.Session,
        fmt.Sprintf("opencode attach http://127.0.0.1:%d", opts.HostPort),
        "C-m",
    )
    _, err := r.Run("tmux", "attach", "-t", opts.Session)
    return err
}
