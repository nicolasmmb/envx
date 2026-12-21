package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	// WithPrefix("API") automatically applies API_ to defaults and fields:
	// Port default becomes API_PORT and the field looks up API_PORT.
	// Map keys already prefixed as API_PORT are preserved; unprefixed PORT
	// would also be prefixed automatically by envx.
	cfg, err := envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(envx.Map(map[string]string{"API_PORT": "9095"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("port=%d\n", cfg.Port)
}
