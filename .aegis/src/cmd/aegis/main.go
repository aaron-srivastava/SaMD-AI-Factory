package main

import (
    "os"

    "aegis/internal/cli"
    "aegis/internal/system"
)

func main() {
    _ = cli.Run(os.Args, system.OSEnv{}, system.OSRunner{}, os.Stdout)
}
