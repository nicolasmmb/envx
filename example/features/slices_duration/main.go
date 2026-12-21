package main

import (
	"fmt"
	"time"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Hosts   []string      `envx:"name=HOSTS,default=a.example.com,b.example.com"`
	Timeout time.Duration `envx:"name=TIMEOUT,default=30s"`
}

func main() {
	cfg, err := envx.Load[Config](
		envx.WithProvider(envx.Map(map[string]string{"HOSTS": "c.example.com,d.example.com", "TIMEOUT": "45s"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("hosts=%v timeout=%s\n", cfg.Hosts, cfg.Timeout)
}
