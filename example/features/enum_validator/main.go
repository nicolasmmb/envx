package main

import (
	"fmt"

	"github.com/nicolasmmb/envx"
)

type Level int

const (
	LevelInfo Level = iota + 1
	LevelError
)

func (l Level) IsValid() bool { return l == LevelInfo || l == LevelError }

type Config struct {
	Level Level `envx:"name=LEVEL,default=1"`
}

func main() {
	cfg, err := envx.Load[Config](envx.WithProvider(envx.Map(map[string]string{"LEVEL": "2"})))
	if err != nil {
		panic(err)
	}
	fmt.Printf("level=%d\n", cfg.Level)
}
