package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int    `envx:"name=PORT,default=8080"`
	Host string `envx:"name=HOST,default=localhost"`
}

func main() {
	dir, err := os.MkdirTemp("", "envx-file")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"PORT": 9092, "HOST": "file.local"}`), 0o644); err != nil {
		panic(err)
	}

	cfg, err := envx.Load[Config](envx.WithProvider(envx.File(path)))
	if err != nil {
		panic(err)
	}
	fmt.Printf("host=%s port=%d\n", cfg.Host, cfg.Port)
}
