package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	defaults := envx.DefaultsWithPrefix[Config]("API")
	cfg, err := envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(defaults),
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9095"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("port=%d\n", cfg.Port)
}
