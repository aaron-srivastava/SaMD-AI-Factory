package netutil_test

import (
    "net"
    "testing"

    "aegis/internal/netutil"
)

func TestFindFreePort_SkipsInUse(t *testing.T) {
    ln, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    defer ln.Close()

    addr := ln.Addr().(*net.TCPAddr)
    base := addr.Port

    got, err := netutil.FindFreePort(base)
    if err != nil {
        t.Fatal(err)
    }
    if got == base {
        t.Fatalf("expected port != %d", base)
    }
}
