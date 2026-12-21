package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	cfg := envx.MustLoad[Config](
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9091"})),
	)
	fmt.Printf("port=%d\n", cfg.Port)
}
