package main

import (
	"bytes"
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	OldToken string `envx:"name=OLD_TOKEN,deprecated=true"`
}

func main() {
	var buf bytes.Buffer
	cfg, err := envx.Load[Config](
		envx.WithOutput(&buf),
		envx.WithProvider(envx.Map(map[string]string{"OLD_TOKEN": "legacy"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("token=%s logged=%v\n", cfg.OldToken, buf.Len() > 0)
}
