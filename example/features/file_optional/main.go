package main

import (
	"fmt"
	"path/filepath"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	missing := filepath.Join("does-not-exist", "config.json")
	cfg, err := envx.Load[Config](envx.WithProvider(envx.FileOptional(missing)))
	if err != nil {
		panic(err)
	}
	fmt.Printf("port=%d\n", cfg.Port)
}
