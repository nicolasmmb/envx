package main

import (
	"errors"
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func (c *Config) Validate() error {
	if c.Port < 1024 {
		return errors.New("port must be >= 1024")
	}
	return nil
}

func main() {
	cfg, err := envx.Load[Config](
		envx.WithValidator(func(c *Config) error {
			if c.Port > 65000 {
				return errors.New("port too high")
			}
			return nil
		}),
		envx.WithProvider(envx.Map(map[string]string{"PORT": "9096"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("port=%d\n", cfg.Port)
}
