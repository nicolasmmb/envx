package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/nicolasmmb/envx"
)

type Endpoint struct {
	Host string
}

func (e *Endpoint) UnmarshalText(text []byte) error {
	u, err := url.Parse(string(text))
	if err != nil || u.Host == "" || !strings.HasPrefix(string(text), "https://") {
		return fmt.Errorf("invalid endpoint %q", text)
	}
	e.Host = u.Host
	return nil
}

type Config struct {
	Endpoint Endpoint `envx:"name=ENDPOINT,default=https://api.example.com"`
}

func main() {
	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"ENDPOINT": "https://internal.example.com"})))
	if err != nil {
		panic(err)
	}
	fmt.Printf("host=%s\n", cfg.Endpoint.Host)
}
