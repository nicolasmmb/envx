package envx_test

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/nicolasmmb/envx"
)

func ExampleLoad() {
	type Config struct {
		Port int    `envx:"name=PORT,default=8080"`
		Host string `envx:"name=HOST,default=localhost"`
	}

	cfg, err := envx.Load[Config](
		envx.WithProvider(envx.Map(map[string]string{"HOST": "example.com"})),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(cfg.Host, cfg.Port)
	// Output: example.com 8080
}

func ExampleWithPrefix() {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	cfg, err := envx.Load[Config](
		envx.WithPrefix("API"),
		envx.WithProvider(envx.Map(map[string]string{"API_PORT": "9090"})),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(cfg.Port)
	// Output: 9090
}

func ExampleWithValidator() {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	cfg, err := envx.Load[Config](
		envx.WithValidator(func(cfg *Config) error {
			if cfg.Port < 1024 {
				return fmt.Errorf("port %d is too low", cfg.Port)
			}
			return nil
		}),
		envx.WithProvider(envx.Map(map[string]string{"PORT": "80"})),
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(cfg.Port)
	// Output: envx: config: validation failed: port 80 is too low
}

func ExampleLoader() {
	type Config struct {
		Port int `envx:"name=PORT,default=8080"`
	}

	loader := envx.NewLoader[Config]()
	if _, err := loader.Load(); err != nil {
		fmt.Println(err)
		return
	}
	cfg := loader.Get() // read-only; do not modify
	fmt.Println(cfg.Port, loader.Version())
	// Output: 8080 1
}

func ExamplePrintTo() {
	type Config struct {
		Port  int    `envx:"name=PORT"`
		Token string `envx:"name=TOKEN,secret=true"`
	}

	cfg := &Config{Port: 8080, Token: "supersecretvalue"}
	var buf bytes.Buffer
	envx.PrintTo(&buf, cfg)
	fmt.Println(strings.Contains(buf.String(), "sup***lue"))
	// Output: true
}
