package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	cfg, err := envx.Load[Config](
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9093"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("port=%d\n", cfg.Port)
}
