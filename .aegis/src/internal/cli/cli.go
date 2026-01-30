package cli

import (
    "fmt"
    "io"
    "os"

    "aegis/internal/netutil"
    "aegis/internal/orchestrator"
    "aegis/internal/system"
    "aegis/internal/workspace"
)

type Env interface {
    Getenv(key string) string
}

func Run(args []string, env Env, runner system.Runner, out io.Writer) error {
    if len(args) < 2 {
        fmt.Fprintln(out, usage())
        return fmt.Errorf("missing command")
    }
    switch args[1] {
    case "open":
        return runOpen(env, runner)
    case "reload":
        return runReload(env, runner)
    default:
        fmt.Fprintln(out, usage())
        return fmt.Errorf("unknown command")
    }
}

func runOpen(env Env, runner system.Runner) error {
    opts, err := resolveOptions()
    if err != nil {
        return err
    }
    return orchestrator.Open(opts, runner)
}

func runReload(env Env, runner system.Runner) error {
    opts, err := resolveOptions()
    if err != nil {
        return err
    }
    return orchestrator.Reload(opts, runner)
}

func resolveOptions() (orchestrator.Options, error) {
    cwd, err := os.Getwd()
    if err != nil {
        return orchestrator.Options{}, err
    }
    root, err := workspace.ResolveRepoRoot(cwd)
    if err != nil {
        return orchestrator.Options{}, err
    }
    port, err := netutil.FindFreePort(42000)
    if err != nil {
        return orchestrator.Options{}, err
    }
    return orchestrator.Options{
        Root:     root,
        Session: workspace.SessionName(root),
        HostPort: port,
    }, nil
}

func usage() string {
    return "Usage: aegis open|reload"
}
