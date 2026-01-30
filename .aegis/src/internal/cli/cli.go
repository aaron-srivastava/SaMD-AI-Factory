package cli

import (
    "fmt"
    "io"
)

type Env interface {
    Getenv(key string) string
}

type Runner interface {
    Run(name string, args ...string) (string, error)
}

func Run(args []string, env Env, runner Runner, out io.Writer) error {
    if len(args) < 2 {
        fmt.Fprintln(out, usage())
        return fmt.Errorf("missing command")
    }
    switch args[1] {
    case "open", "reload":
        return nil
    default:
        fmt.Fprintln(out, usage())
        return fmt.Errorf("unknown command")
    }
}

func usage() string {
    return "Usage: aegis open|reload"
}
