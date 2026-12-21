package main

import (
	"fmt"
	"os"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port int `envx:"name=PORT,default=8080"`
}

func main() {
	os.Setenv("PORT", "7000")
	defer os.Unsetenv("PORT")

	custom := envx.WithProvider(envx.Map(map[string]string{"PORT": "9000"}))

	envWins, err := envx.Load[Config](custom)
	if err != nil {
		panic(err)
	}
	customWins, err := envx.Load[Config](
		envx.WithPrecedence(envx.PrecedenceCustomWins),
		custom,
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("envWins=%d customWins=%d\n", envWins.Port, customWins.Port)
}
