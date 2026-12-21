package main

import (
	"errors"
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int    `envx:"name=PORT"`
	Host string `envx:"name=HOST,required=true"`
}

func main() {
	_, err := envx.Load[Config](
		envx.WithProvider(envx.Map(map[string]string{"PORT": "bad", "HOST": ""})),
	)
	var multi *envx.MultiError
	fmt.Printf("multi=%v parse=%v\n",
		errors.As(err, &multi),
		errors.Is(err, envx.ErrParse),
	)
	if multi != nil {
		fmt.Printf("count=%d\n", len(multi.Errors))
	}
}
