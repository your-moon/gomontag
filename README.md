# MonTag Parser

[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.24-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

A lightweight Go library for parsing custom `mon` struct tags, designed to map JSON keys to Mongolian (or any custom) field names. Perfect for applications requiring multi-language support or custom field mappings.

## Features

- 🏷️ Custom tag parsing with JSON or field name pairing
- 🔄 Nested struct support with customizable separator
- 📦 Array/slice detection with type information
- 🔒 Circular reference safe
- ⚡ Zero dependencies
- 🛡️ Error handling (no panics)
- 🎯 Helper methods (ToMap, Find, Filter)
- 📊 Rich metadata (field names, types, indexes, options)

## Installation

```bash
go get github.com/techpartners-asia/montag
```

## Quick Start

### API 1: Pair with JSON Tags (Recommended)

```go
package main

import (
    "fmt"
    "github.com/techpartners-asia/montag"
)

type User struct {
    Name  string `json:"name" mon:"Нэр"`
    Email string `json:"email" mon:"Имэйл"`
    Phone string `json:"phone" mon:"Утас"`
}

func main() {
    tags, err := montag.ParseMonTags(User{})
    if err != nil {
        panic(err)
    }

    for _, tag := range tags {
        fmt.Printf("%s -> %s\n", tag.JSONKey, tag.MonValue)
    }
    // Output:
    // name -> Нэр (uses json tag as key)
    // email -> Имэйл
    // phone -> Утас
}
```

### API 2: Pair with Struct Field Names

```go
type User struct {
    Name  string `json:"name" mon:"Нэр"`
    Email string `json:"email" mon:"Имэйл"`
}

tags, _ := montag.ParseMonTagsWithFieldNames(User{})

for _, tag := range tags {
    fmt.Printf("%s -> %s\n", tag.JSONKey, tag.MonValue)
}
// Output:
// Name -> Нэр (uses struct field name, ignores json tag)
// Email -> Імейл
```

### API 3: List Only Tag Values

```go
type User struct {
    Name  string `json:"name" mon:"Нэр"`
    Email string `json:"email" mon:"Имэйл"`
    Phone string `json:"phone" mon:"Утас"`
}

values, _ := montag.ListMonTags(User{})
// values = ["Нэр", "Имэйл", "Утас"]

// Perfect for CSV headers, dropdown labels, etc.
```

## Usage

### Three APIs to Choose From

The library provides **3 APIs** for different use cases:

**1. `ParseMonTags()`** - Pairs mon tags with JSON keys

- Uses `json` tag value as the key
- Falls back to field name if no `json` tag
- Best for JSON APIs, REST endpoints, database columns

**2. `ParseMonTagsWithFieldNames()`** - Pairs mon tags with struct field names

- Always uses Go struct field name as the key
- Ignores `json` tags completely
- Best for internal operations, direct struct mapping

**3. `ListMonTags()`** - Returns only tag values

- Simple string slice of mon values
- No keys, no metadata, just localized values
- Best for CSV headers, dropdown labels, quick listings

### Basic Struct

```go
type Product struct {
    Name  string  `json:"name" mon:"Нэр"`
    Price float64 `json:"price" mon:"Үнэ"`
}

// API 1: With JSON tags
tags, _ := montag.ParseMonTags(Product{})
// [{JSONKey: "name", MonValue: "Нэр"}, {JSONKey: "price", MonValue: "Үнэ"}]

// API 2: With field names
tags, _ := montag.ParseMonTagsWithFieldNames(Product{})
// [{JSONKey: "Name", MonValue: "Нэр"}, {JSONKey: "Price", MonValue: "Үнэ"}]
```

### Without JSON Tags

```go
type Product struct {
    Name  string `mon:"Нэр"`
    Price float64 `mon:"Үнэ"`
}

// Both APIs work the same without JSON tags
tags, _ := montag.ParseMonTags(Product{})
// [{JSONKey: "Name", MonValue: "Нэр"}, {JSONKey: "Price", MonValue: "Үнэ"}]
```

### Tag Options

```go
type User struct {
    Name  string `json:"name" mon:"Нэр,required"`
    Email string `json:"email" mon:"Имэйл,required,trim"`
}

tags, _ := montag.ParseMonTags(User{})
// tags[0].Options = ["required"]
// tags[1].Options = ["required", "trim"]
```

### Nested Structures

```go
type Address struct {
    Street string `json:"street" mon:"гудамж"`
    City   string `json:"city" mon:"хот"`
}

type Profile struct {
    Name    string  `json:"name" mon:"Нэр"`
    Address Address `json:"address" mon:"Хаяг"`
}

tags, _ := montag.ParseMonTags(Profile{})
// Returns:
// [{JSONKey: "name", MonValue: "Нэр"},
//  {JSONKey: "address.street", MonValue: "Хаяг.гудамж"},
//  {JSONKey: "address.city", MonValue: "Хаяг.хот"}]
```

### Custom Options

```go
// Custom separator
opts := montag.Options{
    Separator: "/",
    TagName:   "mon",
}
tags, _ := montag.ParseMonTagsWithOptions(Profile{}, opts)
// Returns: [{JSONKey: "address/street", ...}]
```

### Array/Slice Fields

```go
type Order struct {
    Items []string `json:"items" mon:"Бараанууд"`
}

tags, _ := montag.ParseMonTags(Order{})
// Returns: [{JSONKey: "items", MonValue: "Бараанууд", IsArray: true, ArrayType: <string type>}]
```

### Helper Methods

```go
type User struct {
    Name  string `json:"name" mon:"Нэр"`
    Email string `json:"email" mon:"Имэйл"`
}

tags, _ := montag.ParseMonTags(User{})

// Convert to map
m := tags.ToMap()
// m = {"name": "Нэр", "email": "Имэйл"}

// Find by JSON key
tag := tags.FindByJSONKey("email")
// tag.MonValue = "Имэйл"

// Find by mon value
tag = tags.FindByMonValue("Нэр")
// tag.JSONKey = "name"

// Filter arrays only
arrays := tags.Arrays()

// Filter primitives only
primitives := tags.Primitives()

// Filter nested fields only
nested := tags.Nested()
```

### Skipping Fields

```go
type User struct {
    Name     string `json:"name" mon:"Нэр"`
    Password string `json:"password" mon:"-"`          // Skipped
    Internal string `json:"internal"`                   // Skipped (no mon tag)
}

tags, _ := montag.ParseMonTags(User{})
// Returns: [{JSONKey: "name", MonValue: "Нэр"}]
```

### Error Handling

```go
tags, err := montag.ParseMonTags(nil)
// err = montag.ErrNilInput

tags, err := montag.ParseMonTags("not a struct")
// err = montag.ErrInvalidInput

tags, err := montag.ParseMonTags(User{})
// err = nil, tags contains results
```

## API Reference

### Types

#### MonTag

```go
type MonTag struct {
    JSONKey    string        // JSON field key
    MonValue   string        // Mongolian/custom value from mon tag
    FieldName  string        // Original struct field name
    FieldType  reflect.Type  // Full type information
    FieldIndex int           // Position in struct
    IsArray    bool          // True if field is array/slice
    ArrayType  reflect.Type  // Element type (if IsArray is true)
    Options    []string      // Tag options (e.g., ["required", "trim"])
}
```

#### MonTags

```go
type MonTags []MonTag

// Methods
func (tags MonTags) ToMap() map[string]string
func (tags MonTags) FindByJSONKey(key string) *MonTag
func (tags MonTags) FindByMonValue(value string) *MonTag
func (tags MonTags) Arrays() MonTags
func (tags MonTags) Primitives() MonTags
func (tags MonTags) Nested() MonTags
```

#### Options

```go
type Options struct {
    Separator      string  // Default: "."
    TagName        string  // Default: "mon"
    UseJSONKey     bool    // If true, use json tag; if false, use field name
    FallbackToName bool    // If true, fall back to field name when json tag missing
}
```

### Functions

#### ParseMonTags

```go
func ParseMonTags(s interface{}) (MonTags, error)
```

**API 1**: Parses `mon` tags paired with JSON keys.

Uses `json` tag as key, falls back to field name if missing.

**Returns:**

- MonTags collection with helper methods
- Error if input is invalid (ErrNilInput, ErrInvalidInput)

#### ParseMonTagsWithFieldNames

```go
func ParseMonTagsWithFieldNames(s interface{}) (MonTags, error)
```

**API 2**: Parses `mon` tags paired with struct field names.

Always uses struct field name as key, ignores `json` tags.

**Returns:**

- MonTags collection with helper methods
- Error if input is invalid

#### ListMonTags

```go
func ListMonTags(s interface{}) ([]string, error)
```

**API 3**: Extracts only mon tag values as a simple string slice.

Returns just the localized values without keys or metadata.

**Returns:**

- String slice of mon values in field order
- Error if input is invalid

**Use case:** CSV headers, dropdown options, quick listings

#### ParseMonTagsWithOptions

```go
func ParseMonTagsWithOptions(s interface{}, opts Options) (MonTags, error)
```

Parses tags with custom options (separator, tag name, key source).

#### DefaultOptions

```go
func DefaultOptions() Options
```

Returns default parsing options (uses JSON keys).

#### FieldNameOptions

```go
func FieldNameOptions() Options
```

Returns options for field name mode (ignores JSON tags)

## Tag Rules

| Tag           | Behavior               | Example                 |
| ------------- | ---------------------- | ----------------------- |
| `mon:"value"` | Maps to custom value   | `mon:"Нэр"`             |
| `mon:"-"`     | Skips field            | Won't appear in results |
| `mon:""`      | Empty tag, skips field | Won't appear in results |
| No `mon` tag  | Skips field            | Won't appear in results |
| `json:"-"`    | Skips field            | Won't appear in results |

## Use Cases

- **Internationalization (i18n)** - Map struct fields to translated field names
- **Data Export** - Generate localized CSV/Excel headers
- **API Documentation** - Create multi-language API documentation
- **Form Generation** - Build forms with localized labels
- **Database Mapping** - Map JSON fields to localized database columns

## Testing

Run the test suite:

```bash
go test -v
```

Run benchmarks:

```bash
go test -bench=.
```

## Performance

MonTag Parser is designed for efficiency with pre-allocated memory and optimized reflection:

```
BenchmarkParseMonTags-8           500000    2400 ns/op
BenchmarkParseMonTagsPointer-8    500000    2450 ns/op
```

Test coverage: **93%+**

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

Built with ❤️ for the Go community by [Tech Partners Asia](https://github.com/techpartners-asia)

---

**Questions?** Open an issue or reach out to the maintainers.
