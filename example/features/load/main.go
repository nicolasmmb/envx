package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int    `envx:"name=PORT,default=8080"`
	Host string `envx:"name=HOST,default=localhost"`
}

func main() {
	cfg, err := envx.Load[Config](
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9090"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("host=%s port=%d\n", cfg.Host, cfg.Port)
}
