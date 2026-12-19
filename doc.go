// Package envx provides type-safe configuration loading for Go applications.
//
// # Sources and precedence
//
// Load merges values from defaults declared in envx tags, the .env file in the
// working directory, custom providers added with WithProvider, and environment
// variables. Later sources override earlier ones. WithPrecedence changes
// whether environment variables or custom providers win.
//
// # Tag syntax
//
//	envx:"name=NAME,required=true,secret=true,default=8080"
//	envx:"-" // ignore the field
//
// Field names become SCREAMING_SNAKE_CASE keys when name is omitted. Nested
// structs use the field name as a key prefix. Anonymous embedded structs
// promote their fields without a prefix unless they have a name tag.
// A name tag must be SCREAMING_SNAKE_CASE; an invalid name fails with
// ErrInvalidTag. Provider keys from Map, .env, and custom providers must also
// be SCREAMING_SNAKE_CASE; an invalid key fails with ErrInvalidKey. envx does
// not change key case.
//
// # Supported types
//
// Strings, booleans, signed and unsigned integers, floats, time.Duration,
// slices (comma-separated or JSON arrays), pointers, nested structs, and types
// that implement encoding.TextUnmarshaler are supported.
//
// # Enum validation
//
// Enum values are validated from the type itself by implementing Enum,
// EnumValidator or encoding.TextUnmarshaler. The enum struct tag is not
// supported. A field with no value keeps its zero value and skips enum
// validation; use required=true when a value must be present.
//
// # Errors
//
// Load returns *Error for a single field error and *MultiError when more than
// one field fails. Use errors.Is and errors.As to inspect sentinel errors and
// the original causes. A type mismatch in WithOnReload or WithValidator returns
// ErrInvalidOption from Load or StartWatching.
package envx
