package main

import (
    "os"

    "aegis/internal/cli"
)

func main() {
    _ = cli.Run(os.Args, nil, nil, os.Stdout)
}
