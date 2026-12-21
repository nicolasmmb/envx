package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port    *int `envx:"name=PORT,default=8080"`
	Missing *int `envx:"name=MISSING_POOL"`
	Nested  *struct {
		Enabled bool `envx:"name=ENABLED,default=true"`
	} `envx:"name=NESTED"`
}

func main() {
	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"NESTED_ENABLED": "false"})))
	if err != nil {
		panic(err)
	}
	fmt.Printf("port=%d missingNil=%v nestedNil=%v nestedEnabled=%v\n",
		*cfg.Port, cfg.Missing == nil, cfg.Nested == nil, !cfg.Nested.Enabled)
}
