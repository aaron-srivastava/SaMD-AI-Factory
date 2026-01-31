package netutil

import (
    "fmt"
    "net"
)

func FindFreePort(base int) (int, error) {
    for p := base; p < base+1000; p++ {
        ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
        if err == nil {
            _ = ln.Close()
            return p, nil
        }
    }
    return 0, fmt.Errorf("no free port found")
}
