package main

import (
    "fmt"
    "log"
    "os"

    "github.com/professional-auth-system/internal/config"
    "github.com/professional-auth-system/internal/crypto"
)

func main() {
    // Load configuration (reads env vars)
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("config load error: %v", err)
    }
    hasher := crypto.NewPasswordHasher(&cfg.Password)
    // Password can be passed as first argument or default
    pwd := "Password123!"
    if len(os.Args) > 1 {
        pwd = os.Args[1]
    }
    hash, err := hasher.HashPassword(pwd)
    if err != nil {
        log.Fatalf("hash error: %v", err)
    }
    fmt.Println(hash)
}
