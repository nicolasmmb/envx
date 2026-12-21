package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type databaseConfig struct {
	URL string `envx:"name=URL,required=true"`
}

type Config struct {
	databaseConfig
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	cfg, err := envx.Load[Config](
		envx.WithProvider(envx.Map(map[string]string{"URL": "postgres://localhost/db"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("url=%s port=%d\n", cfg.URL, cfg.Port)
}
