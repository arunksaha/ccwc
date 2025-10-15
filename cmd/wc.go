package main

import (
    "fmt"
    "os"
    "github.com/arunksaha/coding-challenges/wc"
)

func main() {
    var cfg wc.Config
    err := wc.ParseArgs(&cfg, os.Args[1:], os.Stderr)
    if err != nil {
        fmt.Printf("fatal error: %v\n", err)
        return
    }

    wc.Wc(cfg, os.Stderr)
}
