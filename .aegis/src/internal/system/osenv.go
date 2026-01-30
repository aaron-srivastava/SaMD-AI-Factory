package system

import "os"

type OSEnv struct{}

func (OSEnv) Getenv(key string) string { return os.Getenv(key) }
