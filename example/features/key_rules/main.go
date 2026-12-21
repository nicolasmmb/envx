package main

import (
	"errors"
	"fmt"

	"github.com/nicolasmmb/envx"
)

type AutoConfig struct {
	Port int `envx:"name=PORT,default=8080"`
}

type NamedConfig struct {
	Port int `envx:"name=port,default=8080"`
}

func main() {
	ok, err := envx.Load[AutoConfig](envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"})))
	if err != nil {
		panic(err)
	}
	fmt.Printf("auto=%d\n", ok.Port)

	_, err = envx.Load[AutoConfig](envx.WithProvider(envx.Map(map[string]string{"port": "9000"})))
	fmt.Printf("lowercase-auto=%v\n", errors.Is(err, envx.ErrInvalidKey))

	named, err := envx.Load[NamedConfig](envx.WithProvider(envx.Map(map[string]string{"port": "9100"})))
	if err != nil {
		panic(err)
	}
	fmt.Printf("named=%d\n", named.Port)
}
