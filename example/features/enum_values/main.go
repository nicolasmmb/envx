package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Env string

func (Env) EnumValues() []string { return []string{"dev", "prod"} }

type Config struct {
	Env Env `envx:"name=ENV,default=dev"`
}

func main() {
	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"ENV": "prod"})))
	if err != nil {
		panic(err)
	}
	fmt.Printf("env=%s\n", cfg.Env)
}
