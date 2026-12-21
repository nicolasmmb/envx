package main

import (
	"errors"
	"fmt"

	"github.com/nicolasmmb/envx"
)

type ConfigA struct {
	Port int `envx:"name=PORT,default=8080"`
}

type ConfigB struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	_, err := envx.Load[ConfigA](
		envx.WithValidator(func(c *ConfigB) error { return nil }),
	)
	fmt.Printf("invalidOption=%v\n", errors.Is(err, envx.ErrInvalidOption))
}
