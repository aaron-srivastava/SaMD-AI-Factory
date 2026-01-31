package system

type Runner interface {
    Run(name string, args ...string) (string, error)
}
