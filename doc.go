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
// # Key naming rules
//
// All providers use the same field-key matching rules. Env ignores unrelated
// lowercase variables, while other providers reject unknown lowercase keys
// with ErrInvalidKey.
//
// When name is omitted, the field key is the field name in SCREAMING_SNAKE_CASE
// (Port -> PORT, DatabaseURL -> DATABASE_URL) and the key must be
// SCREAMING_SNAKE_CASE. A lowercase key for an auto-named field fails with
// ErrInvalidKey. A field with name matches the tag value exactly, whatever its
// case. A nil nested pointer is optional unless the pointer field itself has
// required=true; required leaves inside it are not checked while the pointer is
// nil. An unexported embedded struct value is supported; an unexported embedded
// pointer returns ErrUnsupportedType because it cannot be allocated.
//
// When name is present, envx matches the tag value exactly, whatever its case:
// name=port matches port and does not match PORT; name=MyKey matches MyKey.
//
// Nested structs prefix leaf keys with the parent field name in
// SCREAMING_SNAKE_CASE plus "_" (Server.Port -> SERVER_PORT). A nested field
// whose name already starts with the parent path uses that name as the full
// key (Database.URL with name=DATABASE_URL -> DATABASE_URL). Anonymous
// embedded structs promote fields without a prefix unless they have a name
// tag.
//
// WithPrefix uppercases the prefix and adds it with "_" to the field key:
// WithPrefix("API") + Port -> API_PORT; WithPrefix("API") + name=port ->
// API_port.
//
// JSON keys keep their exact case and nested objects are flattened with "_" as
// written: {"SERVER":{"port":9000}} -> SERVER_port. Lowercase JSON keys fail
// with ErrInvalidKey unless they exactly match a name tag.
//
// Environment variables are read as-is. Unrelated lowercase variables are
// ignored. A lowercase env key that matches an auto-named field fails with
// ErrInvalidKey. A missing value fails only when required=true; otherwise the
// default or zero value is used.
//
// # Supported types
//
// Strings, booleans, signed and unsigned integers, floats, time.Duration,
// slices (comma-separated or JSON arrays), pointers, nested structs, and types
// that implement encoding.TextUnmarshaler are supported.
//
// # Enum validation
//
// Enum values are validated from the type itself. EnumValues and IsValid run
// after parsing; EnumValues takes precedence and IsValid is called only when
// Enum is absent or EnumValues is empty. An empty EnumValues list rejects every
// loaded value. encoding.TextUnmarshaler decodes and validates during parsing
// (UnmarshalText); its error is wrapped as ErrParse. The enum struct tag is not
// supported. A field with no value keeps its zero value and skips validation;
// use required=true when a value must be present.
//
// # Errors
//
// Load returns *Error for a single field error and *MultiError when more than
// one field fails. Use errors.Is and errors.As to inspect sentinel errors and
// the original causes. A type mismatch in WithOnReload or WithValidator returns
// ErrInvalidOption from Load or StartWatching. ErrInvalidKey means a provider
// key violates the key naming rules.
package envx
