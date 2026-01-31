package workspace

import (
    "os"
    "path/filepath"
)

func ResolveRepoRoot(start string) (string, error) {
    cur := start
    for {
        if _, err := os.Stat(filepath.Join(cur, ".git")); err == nil {
            return cur, nil
        }
        parent := filepath.Dir(cur)
        if parent == cur {
            return start, nil
        }
        cur = parent
    }
}

func SessionName(root string) string {
    base := filepath.Base(root)
    return "aegis-" + base
}
