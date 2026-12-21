package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type staticProvider struct {
	values map[string]any
}

func (p staticProvider) Values() (map[string]any, error) {
	return p.values, nil
}

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	provider := staticProvider{values: map[string]any{"PORT": "9094"}}
	cfg, err := envx.Load[Config](envx.WithProvider(provider))
	if err != nil {
		panic(err)
	}
	fmt.Printf("port=%d\n", cfg.Port)
}
