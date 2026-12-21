package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/nicolasmmb/envx"
)

type Config struct {
	Port   int    `envx:"name=PORT"`
	Secret string `envx:"name=SECRET,secret=true"`
}

func main() {
	cfg := &Config{Port: 8080, Secret: "supersecretvalue"}
	var buf bytes.Buffer
	envx.PrintTo(&buf, cfg)
	fmt.Printf("masked=%v\n", strings.Contains(buf.String(), "sup***lue"))
}
