package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	dir, err := os.MkdirTemp("", "envx-watch")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"PORT": 8080}`), 0o644); err != nil {
		panic(err)
	}

	reloaded := make(chan int, 1)
	loader := envx.NewLoader[Config](
		envx.WithProvider(envx.File(path)),
		envx.WithWatch(path, 10*time.Millisecond),
		envx.WithOnReload(func(old, new *Config) {
			select {
			case reloaded <- new.Port:
			default:
			}
		}),
		envx.WithOnReloadError(func(err error) {
			fmt.Println("reload error:", err)
		}),
	)
	if _, err := loader.Load(); err != nil {
		panic(err)
	}
	if err := loader.StartWatching(); err != nil {
		panic(err)
	}
	defer loader.StopWatching()

	if err := os.WriteFile(path, []byte(`{"PORT": 9097}`), 0o644); err != nil {
		panic(err)
	}

	select {
	case port := <-reloaded:
		fmt.Printf("reloaded=%d version=%d\n", port, loader.Version())
	case <-time.After(time.Second):
		panic("reload timeout")
	}
}
