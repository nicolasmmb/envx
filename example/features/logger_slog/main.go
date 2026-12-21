package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	OldToken string `envx:"name=OLD_TOKEN,deprecated=true"`
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg, err := envx.Load[Config](
		envx.WithSlog(logger),
		envx.WithProvider(envx.Map(map[string]string{"OLD_TOKEN": "legacy"})),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("token=%s\n", cfg.OldToken)
}
