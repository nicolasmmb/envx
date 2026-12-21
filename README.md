<div align="center">

# ⚙️ envx

### Type-safe configuration for Go applications

[![Go Reference](https://pkg.go.dev/badge/github.com/nicolasmmb/envx.svg)](https://pkg.go.dev/github.com/nicolasmmb/envx)
[![Go Report Card](https://goreportcard.com/badge/github.com/nicolasmmb/envx)](https://goreportcard.com/report/github.com/nicolasmmb/envx)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)](https://go.dev/)
[![Latest Release](https://img.shields.io/github/v/release/nicolasmmb/envx?sort=semver&display_name=tag)](https://github.com/nicolasmmb/envx/releases)

**Zero dependencies • Type-safe • Simple API • Hot reload**

[Installation](#-installation) •
[Quick Start](#-quick-start) •
[Documentation](#-documentation) •
[Examples](#-examples)

---

</div>

## ✨ Why envx?

```go
type Config struct {
    Port        int           `envx:"name=PORT,default=8080"`
    DatabaseURL string        `envx:"name=DATABASE_URL,required=true"`
    JWTSecret   string        `envx:"name=JWT_SECRET,secret=true"`
    Timeout     time.Duration `envx:"name=TIMEOUT,default=30s"`
}

cfg := envx.MustLoad[Config]()
```

| Field | Environment Variable |
|-------|---------------------|
| `Port` | `PORT` |
| `DatabaseURL` | `DATABASE_URL` |
| `JWTSecret` | `JWT_SECRET` |
| `Timeout` | `TIMEOUT` |

**That's it.** No boilerplate. No manual parsing. Just define your struct and go.

---

## 🎯 Features

<table>
<tr>
<td width="50%">

### 🚀 Zero Dependencies
Only Go standard library. No external packages.

### 🔒 Type-Safe
Full type safety with Go 1.24+ generics.

### 🐍 Auto Naming
`CamelCase` → `SCREAMING_SNAKE_CASE` automatically.

</td>
<td width="50%">

### ✅ Validation
Required fields, custom validators, and native enums.

### 🔐 Secret Masking
Auto-mask sensitive values in logs.

### 🔄 Hot Reload
Watch files and reload on changes.

</td>
</tr>
</table>

---

## 📦 Installation

```bash
go get github.com/nicolasmmb/envx
```

---

## 🚀 Quick Start

```go
package main

import (
    "fmt"
    "github.com/nicolasmmb/envx"
)

type Config struct {
    Port        int    `envx:"name=PORT,default=8080"`
    DatabaseURL string `envx:"name=DATABASE_URL,required=true"`
    Debug       bool   `envx:"name=DEBUG,default=false"`
}

func main() {
    cfg, err := envx.Load[Config]() // defaults + .env + environment
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("🚀 Server starting on port %d\n", cfg.Port)
}
```

```bash
export DATABASE_URL="postgres://localhost/mydb"
go run main.go
# 🚀 Server starting on port 8080
```

---

## 📖 Documentation

## ✅ Common Recipes

### 1) Defaults + .env + Environment (most common)

```go
type Config struct {
    Port        int    `envx:"name=PORT,default=8080"`
    DatabaseURL string `envx:"name=DATABASE_URL,required=true"`
}

cfg := envx.MustLoad[Config]()
```

### 2) JSON file + Environment

```go
type Config struct {
    Port int `envx:"name=PORT,default=8080"`
}

cfg := envx.MustLoad[Config](
    envx.WithProvider(envx.File("config.json")),
)
```

### 3) Prefix for Multi-App Envs

```go
type Config struct {
    Port int `envx:"name=PORT,default=8080"`
}

cfg := envx.MustLoad[Config](
    envx.WithPrefix("API"),
)
// reads API_PORT, API_DATABASE_URL, etc.
```

### 4) Validation (type-safe)

```go
type Config struct {
    Port int `envx:"name=PORT,default=8080"`
}

cfg := envx.MustLoad[Config](
    envx.WithValidator(func(cfg *Config) error {
        if cfg.Port < 1024 {
            return fmt.Errorf("port must be >= 1024")
        }
        return nil
    }),
)
```

### 5) Hot Reload

```go
loader := envx.NewLoader[Config](
    envx.WithProvider(envx.File("config.json")),
    envx.WithWatch("config.json", 5*time.Second),
    envx.WithOnReload(func(old *Config, new *Config) {
        log.Printf("reloaded: %d -> %d", old.Port, new.Port)
    }),
)

cfg, err := loader.Load()
if err != nil {
    log.Fatal(err)
}
_ = loader.StartWatching()
defer loader.StopWatching()
```

### 6) Complete End-to-End Setup

See `example/complete/main.go` for a full setup with:
- prefix + defaults + `.env` + environment
- custom provider + precedence mode
- type-safe validator
- native enum with `EnumValues`
- hot reload callbacks (`OnReload` + `OnReloadError`)

### Struct Tags

| Tag | Description | Example |
|:----|:------------|:--------|
| `envx` | Unified config tag | `envx:"name=PORT,required=true,secret=true,default=8080"` |

Use `envx:"-"` to ignore a field.
Use `deprecated=true` to log a warning when a key is used.
Comma-separated slice defaults must be quoted in the tag, for example `default="development,staging"`.
Enum values are declared by the type, not by tags. See [Enums](#enums).

### Key Naming Rules

All providers (`Env`, `Map`, `.env`, JSON, custom providers) follow the same key rules.

#### Field without `name`

The key is the field name in `SCREAMING_SNAKE_CASE`:

| Field | Key |
|---|---|
| `Port` | `PORT` |
| `DatabaseURL` | `DATABASE_URL` |
| `Server.Port` | `SERVER_PORT` |

The key must be `SCREAMING_SNAKE_CASE`. A lowercase key is an error (`ErrInvalidKey`) for fields without `name`:

| Source | Input | Result |
|---|---|---|
| `Map` | `{"PORT": "9000"}` | accepted |
| `Map` | `{"port": "9000"}` | `ErrInvalidKey` |
| `.env` | `PORT=9000` | accepted |
| `.env` | `port=9000` | `ErrInvalidKey` |
| env | `PORT=9000` | accepted |
| env | `port=9000` | `ErrInvalidKey` |
| JSON | `{"PORT": 9000}` | accepted |
| JSON | `{"port": 9000}` | `ErrInvalidKey` |

#### Field with `name`

The key is the exact `name` value, whatever its case. Matching is case-sensitive:

```go
type Config struct {
    Port  int `envx:"name=port,default=8080"`
    Value int `envx:"name=MyKey,default=1"`
}
```

| Source | Input | Result |
|---|---|---|
| `Map` | `{"port": "9000"}` | accepted |
| `Map` | `{"PORT": "9000"}` | does not match; uses default or zero |
| `.env` | `port=9000` | accepted |
| env | `port=9000` | accepted |
| JSON | `{"port": 9000}` | accepted |
| JSON | `{"PORT": 9000}` | does not match |
| `Map` | `{"MyKey": "2"}` | accepted |

`name=PORT` (uppercase) matches `PORT`. A lowercase `port` follows the source rule: for `Map`, `.env`, and JSON it fails with `ErrInvalidKey`; for env it is treated as missing (`ErrRequired` with `required=true`, otherwise default or zero). An optional missing field keeps its default or zero value.

#### Nested structs

The nested struct adds a prefix to leaf keys. The default prefix is the parent field name in `SCREAMING_SNAKE_CASE` plus `_`:

```go
type Config struct {
    Server struct {
        Port int // key SERVER_PORT
    }
    Database struct {
        URL string `envx:"name=DATABASE_URL"` // already starts with DATABASE_ → full key DATABASE_URL
    }
}
```

A nested field with `name=PORT` keeps the exact suffix:

```go
type Server struct {
    Port int `envx:"name=port"`
}
type Config struct {
    Server Server
}
```

Field key: `SERVER_` + `port` = `SERVER_port`.

When a nested field's `name` already starts with the parent path (`DATABASE_URL` inside `Database`), envx uses it as the full key instead of adding the prefix twice.

#### Embedded structs

Anonymous embedded structs promote fields without a prefix:

```go
type Database struct {
    URL string `envx:"name=URL"`
}
type Config struct {
    Database // key URL
}
```

Add a `name` tag on the embedded field to add a prefix:

```go
type Config struct {
    Database `envx:"name=BASE"` // key BASE_URL
}
```

#### JSON nested keys

JSON keys keep their exact case. Nested objects are flattened with `_` exactly as written:

```json
{
  "SERVER": {
    "port": 9000
  }
}
```

Flattened key: `SERVER_port`. It matches `Server.Port` with `name=port`:

```go
type Server struct {
    Port int `envx:"name=port"`
}
type Config struct {
    Server Server
}
```

Lowercase segments produce different keys and follow the same validation rules:

| JSON | Flattened key | Matches |
|---|---|---|
| `{"SERVER": {"PORT": 9000}}` | `SERVER_PORT` | `Server.Port` without `name` |
| `{"SERVER": {"port": 9000}}` | `SERVER_port` | `Server.Port` with `name=port` |
| `{"server": {"port": 9000}}` | `server_port` | invalid: `ErrInvalidKey` |
| `{"server": {"PORT": 9000}}` | `server_PORT` | invalid: `ErrInvalidKey` |

To use lowercase JSON keys, give the nested field a lowercase `name`:

```go
type Server struct {
    Port int `envx:"name=port"`
}
type Config struct {
    Server Server `envx:"name=server"`
}
```

Now `{"server": {"port": 9000}}` flattens to `server_port` and matches.

#### Prefix and key

`WithPrefix` uppercases the prefix and adds `_` to the field key:

| Field | Prefix | Key |
|---|---|---|
| `Port` | `API` | `API_PORT` |
| `Port` with `name=PORT` | `API` | `API_PORT` |
| `Port` with `name=port` | `API` | `API_port` |

The final key goes through the same exact matching.

#### Environment and JSON differences

- Environment variables from the OS are read as-is. Unrelated lowercase variables such as `http_proxy` are ignored unless a config field maps to them (for example `envx:"name=http_proxy"`).
- Lowercase environment keys that match an auto-named field (`port` for `PORT`) fail with `ErrInvalidKey`.
- Lowercase environment keys with the wrong case for an uppercase `name=PORT` are treated as missing; with `required=true` the result is `ErrRequired`.
- JSON keys are not transformed. Lowercase JSON keys fail with `ErrInvalidKey` unless they exactly match a `name` tag.
- A missing value is an error only when `required=true`. Otherwise envx uses the tag `default` or the zero value.

### Enums

envx validates enum values from the type itself. The `enum=` struct tag is no
longer supported and is ignored: declare the accepted values on the enum type and
keep the `envx` tag only for naming, defaults, required checks, and so on.

Go does not expose package constants to reflection, so an enum type must expose
its values through one of these contracts:

| Contract | Use when | envx behavior |
|:---------|:---------|:--------------|
| `EnumValues() []string` | String-backed enums | Checks the loaded value against the returned list |
| `IsValid() bool` | Any underlying kind, especially integer enums | Calls `IsValid` after parsing |
| `encoding.TextUnmarshaler` | Generated enums or custom parsing | Decodes through `UnmarshalText`; the method rejects invalid values |

A field with no value keeps the zero value and skips enum validation. Use `required=true` when a value must be present. An explicit empty string is validated and fails with `ErrParse` unless the enum accepts `""`.

#### Option 1: `EnumValues` (recommended for string enums)

```go
type Environment string

const (
    Development Environment = "development"
    Staging     Environment = "staging"
    Production  Environment = "production"
)

// EnumValues declares the accepted values.
func (Environment) EnumValues() []string {
    return []string{
        string(Development),
        string(Staging),
        string(Production),
    }
}

type Config struct {
    Env Environment `envx:"name=APP_ENV,default=development"`
}
```

Invalid values fail with `ErrParse`:

```text
envx: APP_ENV: parse error: "broken" not in enum (development, staging, production)
```

#### Option 2: `IsValid` (any enum type)

Implement `IsValid() bool` when the type validates itself. This works for any
underlying kind, including integer enums:

```go
type LogLevel int

const (
    Debug LogLevel = iota
    Info
    Warn
    Error
)

func (l LogLevel) IsValid() bool {
    switch l {
    case Debug, Info, Warn, Error:
        return true
    default:
        return false
    }
}

type Config struct {
    LogLevel LogLevel `envx:"name=LOG_LEVEL,default=1"` // LOG_LEVEL=2
}
```

`EnumValues` is checked first when a type implements both. For integer enums,
`IsValid` receives the parsed numeric value. To accept names such as
`LOG_LEVEL=info`, use `encoding.TextUnmarshaler`.

#### Option 3: `encoding.TextUnmarshaler`

Types implementing `encoding.TextUnmarshaler` are decoded through
`UnmarshalText`. This is useful for enums generated by tools such as `go-enum`
or `enumer`, and for mapping names to integer values:

```go
type LogLevel int

const (
    Debug LogLevel = iota
    Info
    Warn
    Error
)

func (l *LogLevel) UnmarshalText(text []byte) error {
    switch string(text) {
    case "debug":
        *l = Debug
    case "info":
        *l = Info
    case "warn":
        *l = Warn
    case "error":
        *l = Error
    default:
        return fmt.Errorf("invalid log level %q", text)
    }
    return nil
}
```

Errors returned by `UnmarshalText` are wrapped as `ErrParse`, with the config
key in the error message.

#### Enum fields and validation

Native enums work with defaults, `.env`, environment variables, JSON files, and
custom providers. They also work with pointer and slice fields:

```go
type Config struct {
    Env    Environment   `envx:"name=APP_ENV,default=development"`
    Others []Environment `envx:"name=OTHER_ENVS,default=\"development,staging\""`
}
```

- A field with no value is left at its zero value and is not validated.
- Defaults are validated too.
- Slice elements report their index in errors, for example
  `envx: OTHER_ENVS[1]: parse error: "broken" not in enum (...)`.
- `EnumValues` entries are compared against the field's formatted value, so a
  string-backed enum should return the same strings used by its constants.
- Value and pointer receivers are both supported for all three contracts.
- `Enum` takes precedence over `EnumValidator`: if `EnumValues` accepts the value, envx returns `nil` and does not call `IsValid`. `IsValid` runs only when the type does not implement `Enum` or `EnumValues` returns an empty list.
- An empty `EnumValues()` list rejects every loaded value with `ErrParse`.
- `encoding.TextUnmarshaler` is used during parse (`UnmarshalText`) and its error is wrapped as `ErrParse`.

### Supported Types

| Type | Example Value |
|:-----|:--------------|
| `string` | `"hello"` |
| `int`, `int8`..`int64` | `42` |
| `uint`, `uint8`..`uint64` | `42` |
| `float32`, `float64` | `3.14` |
| `bool` | `true`, `false` |
| `time.Duration` | `30s`, `5m`, `1h` |
| `time.Time` | RFC 3339 string via `TextUnmarshaler` |
| `[]T` | comma-separated string or JSON array |
| pointers `*T` | nil when no value; allocated when a value exists |
| `encoding.TextUnmarshaler` | custom parsing |
| Native enums | Implement `Enum`, `EnumValidator` or `encoding.TextUnmarshaler` |
| Nested structs | See below |

### Nested Structs

```go
type Config struct {
    Server struct {
        Host string `envx:"name=HOST,default=0.0.0.0"`
        Port int    `envx:"name=PORT,default=8080"`
    }
    Database struct {
        URL      string `envx:"name=DATABASE_URL,required=true"`
        PoolSize int    `envx:"name=POOL_SIZE,default=10"`
    }
}
```

```bash
export SERVER_HOST="localhost"
export SERVER_PORT="3000"
export DATABASE_URL="postgres://localhost/db"
export DATABASE_POOL_SIZE="20"
```

Embedded (anonymous) structs promote their fields like `encoding/json`. `type Config struct { Database }` reads `URL`, not `DATABASE_URL`. Add a `name` tag on the embedded field to add a prefix. An unexported embedded struct value participates in parse, defaults, required, enum and `Print`; an unexported embedded pointer cannot be allocated and returns `ErrUnsupportedType` with a clear message. A nil nested struct pointer is treated as optional unless the pointer field has `required=true`; required leaves inside it are not checked while the pointer is nil.

---

## 🔧 Advanced Usage

### Environment Prefix

```go
cfg, _ := envx.Load[Config](
    envx.WithPrefix("MYAPP"),
)
// Port → MYAPP_PORT
// DatabaseURL → MYAPP_DATABASE_URL
```

> Prefix is strict: when set, only prefixed variables are considered (defaults are automatically mapped with the prefix). Unprefixed keys from `Map` and `File` are automatically prefixed; explicit `name` values keep their case.

### Multiple Sources

```go
cfg, _ := envx.Load[Config](                   // Defaults + .env + environment
    envx.WithProvider(envx.FileOptional("config.json")), // optional file
)
```

> `Load` gives you a conventional stack: struct defaults → `.env` → environment (highest priority).

### Precedence Control

```go
cfg, _ := envx.Load[Config](
    envx.WithPrecedence(envx.PrecedenceCustomWins),
    envx.WithProvider(envx.Map(map[string]string{
        "PORT": "9000",
    })),
)
```

By default, `PrecedenceEnvWins` is used. Set `PrecedenceCustomWins` when custom providers should override environment variables.

### Custom Validation

```go
cfg, err := envx.Load[Config](
    envx.WithValidator(func(cfg *Config) error {
        if cfg.Port < 1024 {
            return errors.New("port must be >= 1024")
        }
        return nil
    }),
)
```

### Hot Reload

```go
loader := envx.NewLoader[Config](
    envx.WithProvider(envx.File("config.json")),
    envx.WithWatch("config.json", 5*time.Second),
    envx.WithOnReload(func(old *Config, new *Config) {
        log.Printf("⚡ Config reloaded: %d -> %d", old.Port, new.Port)
    }),
)

cfg, err := loader.Load()
if err != nil {
    log.Fatalf("failed to load config: %v", err)
}
if err := loader.StartWatching(); err != nil {
    log.Fatalf("failed to watch config: %v", err)
}
defer loader.StopWatching()

// Get latest config anytime
current := loader.Get()
```

### Custom Provider

```go
type VaultProvider struct {
    Address string
}

func (p *VaultProvider) Values() (map[string]any, error) {
    // Fetch from Vault, AWS SSM, etc.
    return map[string]any{
        "JWT_SECRET": "secret-from-vault",
    }, nil
}

cfg, _ := envx.Load[Config](
    envx.WithProvider(&VaultProvider{Address: "vault:8200"}),
)
```

---

## 🖨️ Printing Config

```go
envx.Print(cfg)
```

```
Configuration:
──────────────────────────────────────────────────
PORT                      = 8080
DATABASE_URL              = postgres://localhost/db
JWT_SECRET                = abc***xyz
DEBUG                     = false
──────────────────────────────────────────────────
```

> 🔐 Secrets are automatically masked based on field name or `envx:"name=JWT_SECRET,secret=true"` tag.

---

## 📁 JSON Config File

`config.json`:
```json
{
  "PORT": 3000,
  "DATABASE_URL": "postgres://prod/db",
  "SERVER": {
    "HOST": "0.0.0.0",
    "PORT": 443
  }
}
```

JSON keys keep their exact case. Nested objects are flattened with `_` as written (`SERVER` + `PORT` → `SERVER_PORT`). Lowercase keys are rejected with `ErrInvalidKey` unless they match a `name` tag exactly. See [Key Naming Rules](#key-naming-rules).

---

## 🧪 Examples

Feature demos live in `example/features/<name>` and each one is self-contained:

| Feature | Folder |
|---|---|
| Basic load + defaults | `example/features/load` |
| `MustLoad` | `example/features/must_load` |
| JSON file provider | `example/features/file_provider` |
| Optional file | `example/features/file_optional` |
| Map provider | `example/features/map_provider` |
| Custom provider | `example/features/custom_provider` |
| Prefix + prefixed defaults (`WithPrefix`) | `example/features/defaults_prefix` |
| Precedence modes | `example/features/precedence` |
| Key rules (`SCREAMING_SNAKE_CASE` / exact `name`) | `example/features/key_rules` |
| Pointers and nested pointers | `example/features/pointers` |
| Embedded structs | `example/features/embedded_structs` |
| `EnumValues` | `example/features/enum_values` |
| `EnumValidator` | `example/features/enum_validator` |
| `encoding.TextUnmarshaler` | `example/features/text_unmarshaler` |
| Slices + duration | `example/features/slices_duration` |
| Validators | `example/features/validation` |
| `MultiError` + `errors.Is/As` | `example/features/multi_error` |
| `WithSlog` | `example/features/logger_slog` |
| `WithOutput` | `example/features/logger_writer` |
| Secret masking with `PrintTo` | `example/features/print` |
| `BuildVersion` | `example/features/version` |
| Watch + reload + `WithOnReloadError` | `example/features/watch_reload` |
| Option type check (`ErrInvalidOption`) | `example/features/option_type_check` |

Run any feature example from the repository root, for example:

```bash
go run ./example/features/key_rules
```

`example/full` combines most features in one program: prefix, `FileOptional`, `Map`, precedence, `WithSlog`, `EnumValues`, `EnumValidator`, `TextUnmarshaler`, embedded struct, pointers, slices, duration, `Validator` interface, `WithValidator`, reload callbacks, watcher, `PrintTo`, `BuildVersion`, `Get` copy and `MultiError`.

<details>
<summary><b>Web Server Configuration</b></summary>

```go
type Config struct {
    Server struct {
        Host         string        `envx:"name=HOST,default=0.0.0.0"`
        Port         int           `envx:"name=PORT,default=8080"`
        ReadTimeout  time.Duration `envx:"name=READ_TIMEOUT,default=5s"`
        WriteTimeout time.Duration `envx:"name=WRITE_TIMEOUT,default=10s"`
    }
    Database struct {
        URL         string `envx:"name=DATABASE_URL,required=true,secret=true"`
        MaxConns    int    `envx:"name=MAX_CONNS,default=25"`
        MaxIdleTime time.Duration `envx:"name=MAX_IDLE_TIME,default=5m"`
    }
    Auth struct {
        JWTSecret     string        `envx:"name=JWT_SECRET,required=true,secret=true"`
        TokenExpiry   time.Duration `envx:"name=TOKEN_EXPIRY,default=24h"`
        RefreshExpiry time.Duration `envx:"name=REFRESH_EXPIRY,default=168h"`
    }
    Features struct {
        Debug      bool     `envx:"name=DEBUG,default=false"`
        CORSOrigins []string `envx:"name=CORS_ORIGINS,default=http://localhost:3000"`
    }
}

func main() {
    cfg := envx.MustLoad[Config]()
    envx.Print(cfg)
    
    // Use cfg.Server.Port, cfg.Database.URL, etc.
}
```

</details>

<details>
<summary><b>Vault Provider</b></summary>

See `example/vault/main.go`:

```go
type appEnv string

const (
    AppEnvDev     appEnv = "dev"
    AppEnvStaging appEnv = "staging"
    AppEnvProd    appEnv = "prod"
)

func (appEnv) EnumValues() []string {
    return []string{"dev", "staging", "prod"}
}

type Config struct {
    DatabaseURL string `envx:"name=DATABASE_URL,required=true"`
    AppEnv      appEnv `envx:"name=APP_ENV"`
    LegacyToken string `envx:"name=LEGACY_TOKEN,deprecated=true"`
}

cfg, _ := envx.Load[Config](
    envx.WithProvider(&vaultProvider{client: client, path: "app/config"}),
)
```

Run from `example/vault` (it has its own `go.mod`, so root module stays zero-dependency):

```bash
cd example/vault
VAULT_ADDR=http://127.0.0.1:8200 VAULT_TOKEN=... go run -tags vault .
```
</details>

<details>
<summary><b>With Validation</b></summary>

```go
type Config struct {
    Port     int    `envx:"name=PORT,default=8080"`
    LogLevel string `envx:"name=LOG_LEVEL,default=info"`
}

func (c *Config) Validate() error {
    if c.Port < 1 || c.Port > 65535 {
        return fmt.Errorf("invalid port: %d", c.Port)
    }
    
    validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
    if !validLevels[c.LogLevel] {
        return fmt.Errorf("invalid log level: %s", c.LogLevel)
    }
    
    return nil
}

func main() {
    cfg, err := envx.Load[Config]()
    if err != nil {
        log.Fatalf("Config error: %v", err)
    }
}
```

</details>

<details>
<summary><b>Multiple Environments</b></summary>

```go
func loadConfig() *Config {
    env := os.Getenv("APP_ENV")
    
    loader := envx.NewLoader[Config]()
    
    // Load environment-specific file
    switch env {
    case "production":
        loader = envx.NewLoader[Config](
            envx.WithProvider(envx.File("config.prod.json")),
        )
    case "staging":
        loader = envx.NewLoader[Config](
            envx.WithProvider(envx.File("config.staging.json")),
        )
    default:
        loader = envx.NewLoader[Config](
            envx.WithProvider(envx.File("config.local.json")),
        )
    }

    cfg, err := loader.Load()
    if err != nil {
        log.Fatalf("config load failed: %v", err)
    }
    return cfg
}
```

</details>

<details>
<summary><b>Complete Example (prefix + precedence + reload)</b></summary>

See `example/complete/main.go` and `example/complete/config.json`:

```bash
APP_DATABASE_URL=postgres://localhost/envx_complete go run ./example/complete
```

Run from the repository root. `example/complete` loads `.env` from the current working directory; copy `example/complete/.env.example` to the repository root `.env` if needed.

The example shows:
- default stack (`defaults -> .env -> env`)
- `WithPrecedence(...)` for custom provider ordering
- validation + reload callbacks + graceful shutdown

</details>

<details>
<summary><b>Full Feature Demo (prefix, validators, watch)</b></summary>

See `example/full/main.go`:

```go
configPath := "example/full/config.json"

loader := envx.NewLoader[Config](
    envx.WithPrefix("APP"),                                  // strict prefix
    envx.WithProvider(envx.FileOptional(configPath)),        // optional JSON/.env
    envx.WithValidator(func(cfg *Config) error {             // type-safe validator
        if cfg.Port < 1024 {
            return fmt.Errorf("APP_PORT must be >= 1024")
        }
        return nil
    }),
    envx.WithOnReload(func(old *Config, new *Config) {
        log.Printf("config reloaded: port %d -> %d", old.Port, new.Port)
    }),
    envx.WithWatch(configPath, 2*time.Second), // hot reload
)

cfg, err := loader.Load()
if err != nil {
    log.Fatalf("failed to load config: %v", err)
}
envx.Print(cfg)

if err := loader.StartWatching(); err != nil {
    log.Fatalf("failed to watch: %v", err)
}
defer loader.StopWatching()
```

Run it from the repository root:
```bash
go run ./example/full
```

`example/full/config.json` supplies the default config. `APP_DATABASE_URL` in the environment overrides the file.

</details>

> ℹ️ When a prefix is set, only prefixed environment variables are read; defaults are auto-prefixed internally so they keep working with `WithPrefix`.

---

## 📚 API Reference

### Load Functions

```go
cfg, err := envx.Load[T](opts...)    // Load with error
cfg := envx.MustLoad[T](opts...)      // Load or panic
```

> ℹ️ `T` must be a struct type; passing primitives or pointer types returns `ErrUnsupportedType`.

### Options

```go
envx.WithPrefix(prefix)        // Env var prefix
envx.WithProvider(p)           // Add provider
envx.WithPrecedence(mode)      // Precedence between env and custom providers
envx.WithValidator(fn)         // Custom validator (type-safe)
envx.WithWatch(path, interval) // File watching
envx.WithOnReload(fn)          // Reload callback
envx.WithOnReloadError(fn)     // Reload error callback
envx.WithLogger(logger)        // Custom logger (implements Printf)
envx.WithOutput(w)             // Convenience to log to a writer
envx.WithSlog(logger)          // Use a *log/slog logger
```

```go
envx.PrecedenceEnvWins
envx.PrecedenceCustomWins
```

> 🔇 By default, envx logs nothing. The last call among `WithOutput`, `WithLogger`, and `WithSlog` wins. A nil logger or writer discards logs.
>
> 🔁 File watching starts only when `WithWatch` is set, the path is non-empty, and the interval is greater than zero. `StartWatching` returns `ErrWatchNotConfigured`, `ErrInvalidOption`, or the initial load error. Missing or unreadable watched files are reported through the logger and `WithOnReloadError`; the last good config is kept.

See [Key Naming Rules](#key-naming-rules) for how keys are built, matched, and validated across all providers. Across providers, the later provider wins.

### Providers

```go
envx.Defaults[T]()             // Struct tag defaults
envx.DefaultsWithPrefix[T](p)  // Defaults with a prefix
envx.Env()                     // Environment variables
envx.File(path)                // JSON or .env file (missing file returns ErrProvider)
envx.FileOptional(path)        // JSON or .env file (missing file is ignored)
envx.Map(m)                    // String map
```

The `.env` parser accepts `KEY=value`, an optional `export ` prefix, blank lines, `#` comment lines, inline comments after whitespace, and single or double quotes around the value. It does not support escape sequences. A `#` inside a quoted value or joined to a non-space character stays in the value.

### Loader (Hot Reload)

```go
loader := envx.NewLoader[T](opts...)
loader.Load()          // Load config
loader.Get()           // Get an independent copy of the current config
loader.Version()       // Count of successful config updates
loader.StartWatching() // Start file watcher (returns error)
loader.StopWatching()  // Stop file watcher
```

`Get()` deep-copies exported fields. Unexported struct fields are copied by value, so reference values inside them (slices, maps, pointers) remain shared.

`StartWatching` loads the initial config synchronously if it has not been loaded yet and returns any load error. Reload callbacks run one at a time in reload order because reloads are serialized. Only the last `WithOnReload` option is kept. Panics in callbacks are recovered and reported to the logger and `WithOnReloadError`. Do not call `StopWatching` from inside a reload callback (it waits for the watcher goroutine). The watcher reloads when the file content changes, including edits with the same modification time and file recreation. A missing watched file is reported and keeps the last good config. `WithOnReloadError` receives initial-load errors, watcher read errors, reload failures, and callback panics; option validation errors are only logged.

The type `T` in `WithOnReload[T]` and `WithValidator[T]` must match the config type used with `Load[T]` or `NewLoader[T]`. A mismatch returns `ErrInvalidOption` from `Load` or `StartWatching` instead of being ignored.

`Print` and `PrintTo(w, cfg)` print the config and mask fields with `secret=true` or names containing `SECRET`, `PASSWORD`, `TOKEN`, or `KEY`. A nil config prints `<nil>`.

### Errors

```go
envx.ErrRequired           // Required field empty
envx.ErrValidation         // Validation failed
envx.ErrParse              // Parse error or invalid enum
envx.ErrUnsupportedType    // Unsupported type
envx.ErrProvider           // Provider failed
envx.ErrWatchNotConfigured // StartWatching called without WithWatch
envx.ErrInvalidOption      // Invalid option value
envx.ErrInvalidKey         // Key violates naming rules (lowercase for auto-named field or unknown lowercase provider key)
envx.ErrInvalidTag         // Reserved for invalid struct tag values
```

All errors wrap their cause with `%w`, so `errors.Is` and `errors.As` work. `Load` collects every field parse/required error: one error returns `*envx.Error`, more than one returns `*envx.MultiError` with `Unwrap() []error`. Provider key validation stops at the first invalid key.

---

## 📦 Versioning

envx follows [Semantic Versioning](https://semver.org/). Releases are generated
by [release-please](https://github.com/googleapis/release-please) from
[Conventional Commits](https://www.conventionalcommits.org/) merged into `main`:

| Commit | Release |
|--------|---------|
| `feat: ...` | minor (`1.1.0`) |
| `fix: ...`, `refactor: ...`, `perf: ...` | patch (`1.0.1`) |
| `docs: ...`, `chore: ...`, `test: ...`, `ci: ...` | none |

A release PR bumps `version.go`; merging it creates the tag and the GitHub
release. Breaking changes (`feat!:`) require a new major version and a `/v2`
module path, so the automation never bumps the major on its own.

```go
fmt.Println(envx.BuildVersion()) // module version embedded in the binary
```

`envx.Version` is kept for compatibility and is deprecated. Use `envx.BuildVersion()`. It returns `"devel"` for local builds and `"unknown"` when build info is unavailable.

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing`)
5. Open a Pull Request

---

## 📄 License

MIT License - see the [LICENSE](LICENSE) file for details.

---

<div align="center">

⭐ Star this repo if you find it useful!

</div>
