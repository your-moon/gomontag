# gomontag

[![Go Reference](https://pkg.go.dev/badge/github.com/your-moon/gomontag.svg)](https://pkg.go.dev/github.com/your-moon/gomontag)
[![Go Report Card](https://goreportcard.com/badge/github.com/your-moon/gomontag)](https://goreportcard.com/report/github.com/your-moon/gomontag)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`gomontag` is a Go library for parsing custom struct tags into structured key-value pairs. It maps JSON keys (or struct field names) to localized tag values, making it useful for internationalization, localized data exports, and dynamic form generation.

## Install

```
go get github.com/your-moon/gomontag
```

Requires Go 1.24+

## Usage

Define structs with `mon` tags alongside your existing `json` tags:

```go
type User struct {
    Name  string `json:"name" mon:"Нэр"`
    Email string `json:"email" mon:"Имэйл"`
    Phone string `json:"phone" mon:"Утас"`
}
```

### ParseMonTags

Pairs `mon` values with JSON keys. Falls back to the struct field name when no `json` tag is present.

```go
tags, err := gomontag.ParseMonTags(User{})
// [{JSONKey:"name", MonValue:"Нэр"}, {JSONKey:"email", MonValue:"Имэйл"}, ...]
```

### ParseMonTagsWithFieldNames

Pairs `mon` values with Go struct field names, ignoring `json` tags entirely.

```go
tags, err := gomontag.ParseMonTagsWithFieldNames(User{})
// [{JSONKey:"Name", MonValue:"Нэр"}, {JSONKey:"Email", MonValue:"Имэйл"}, ...]
```

### ListMonTags

Returns only the tag values as a flat string slice.

```go
values, err := gomontag.ListMonTags(User{})
// ["Нэр", "Имэйл", "Утас"]
```

### Nested structs

Nested structs are flattened with a configurable separator (default `.`):

```go
type Address struct {
    Street string `json:"street" mon:"гудамж"`
    City   string `json:"city" mon:"хот"`
}

type Profile struct {
    Name    string  `json:"name" mon:"Нэр"`
    Address Address `json:"address" mon:"Хаяг"`
}

tags, _ := gomontag.ParseMonTags(Profile{})
// address.street -> Хаяг.гудамж
// address.city   -> Хаяг.хот
```

### Tag options

Options after a comma are captured in `MonTag.Options`:

```go
type Form struct {
    Name  string `json:"name" mon:"Нэр,required"`
    Email string `json:"email" mon:"Имэйл,required,email"`
}

tags, _ := gomontag.ParseMonTags(Form{})
// tags[0].Options = ["required"]
// tags[1].Options = ["required", "email"]
```

### Custom options

```go
opts := gomontag.Options{
    Separator: "/",
    TagName:   "mon",
}
tags, _ := gomontag.ParseMonTagsWithOptions(Profile{}, opts)
// address/street -> Хаяг/гудамж
```

### Helper methods

`MonTags` provides methods for common operations:

```go
tags, _ := gomontag.ParseMonTags(User{})

tags.ToMap()              // map[string]string{"name":"Нэр", "email":"Имэйл", ...}
tags.FindByJSONKey("email") // *MonTag
tags.FindByMonValue("Нэр")  // *MonTag
tags.Arrays()             // fields that are slices/arrays
tags.Primitives()         // non-array, non-nested fields
tags.Nested()             // fields from nested structs
```

### Skipping fields

```go
type User struct {
    Name     string `json:"name" mon:"Нэр"`
    Password string `json:"password" mon:"-"`    // skipped
    Internal string `json:"internal"`             // skipped (no mon tag)
}
```

### Error handling

```go
_, err := gomontag.ParseMonTags(nil)            // gomontag.ErrNilInput
_, err := gomontag.ParseMonTags("not a struct") // gomontag.ErrInvalidInput
```

## API

### Types

```go
type MonTag struct {
    JSONKey    string
    MonValue   string
    FieldName  string
    FieldType  reflect.Type
    FieldIndex int
    IsArray    bool
    ArrayType  reflect.Type
    Options    []string
}

type MonTags []MonTag

type Options struct {
    Separator      string // default: "."
    TagName        string // default: "mon"
    UseJSONKey     bool
    FallbackToName bool
}
```

### Functions

| Function | Description |
|---|---|
| `ParseMonTags(s any) (MonTags, error)` | Parse with JSON key pairing |
| `ParseMonTagsWithFieldNames(s any) (MonTags, error)` | Parse with field name pairing |
| `ListMonTags(s any) ([]string, error)` | Extract tag values only |
| `ParseMonTagsWithOptions(s any, opts Options) (MonTags, error)` | Parse with custom options |
| `DefaultOptions() Options` | Returns default options (JSON key mode) |
| `FieldNameOptions() Options` | Returns field name mode options |

### Tag rules

| Tag | Behavior |
|---|---|
| `mon:"value"` | Mapped to the tag value |
| `mon:"-"` | Field is skipped |
| `mon:""` | Field is skipped |
| No `mon` tag | Field is skipped |
| `json:"-"` | Field is skipped |

## Use cases

- **i18n** — map struct fields to translated names for multilingual APIs
- **Data export** — generate localized CSV or Excel column headers
- **Form generation** — build UI forms with localized labels from struct definitions
- **Documentation** — produce field-level docs in any language

## Testing

```
go test ./...
go test -bench=.
```

## Contributing

Contributions are welcome. Please open an issue to discuss larger changes before submitting a PR.

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Open a pull request

## License

MIT License. See [LICENSE](LICENSE) for details.
