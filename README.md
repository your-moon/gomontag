# MonTag Parser

[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.24-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

A lightweight Go library for parsing custom `mon` struct tags, designed to map JSON keys to Mongolian (or any custom) field names. Perfect for applications requiring multi-language support or custom field mappings.

## Features

- 🏷️ **Custom Tag Parsing** - Extract and map `mon` tags from Go structs
- 🔄 **Nested Struct Support** - Handles deep nesting with dot notation (e.g., `parent.child`)
- 📦 **Array/Slice Detection** - Automatically identifies array fields with type information
- 🔒 **Circular Reference Safe** - Prevents infinite loops in self-referencing structs
- ⚡ **Zero Dependencies** - Uses only Go standard library
- 🎯 **Field Order Preservation** - Maintains original struct field order
- 🚫 **Smart Skipping** - Respects `-` tags and empty tags

## Installation

```bash
go get github.com/techpartners-asia/montag
```

## Quick Start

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
    user := User{}
    tags := montag.ParseMonTags(user)

    for _, tag := range tags {
        fmt.Printf("%s -> %s\n", tag.JSONKey, tag.MonValue)
    }
    // Output:
    // name -> Нэр
    // email -> Имэйл
    // phone -> Утас
}
```

## Usage

### Basic Struct

```go
type Product struct {
    Name  string  `json:"name" mon:"Нэр"`
    Price float64 `json:"price" mon:"Үнэ"`
}

tags := montag.ParseMonTags(Product{})
// Returns: [{JSONKey: "name", MonValue: "Нэр"}, {JSONKey: "price", MonValue: "Үнэ"}]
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

tags := montag.ParseMonTags(Profile{})
// Returns:
// [{JSONKey: "name", MonValue: "Нэр"},
//  {JSONKey: "address.street", MonValue: "Хаяг.гудамж"},
//  {JSONKey: "address.city", MonValue: "Хаяг.хот"}]
```

### Array/Slice Fields

```go
type Order struct {
    Items []string `json:"items" mon:"Бараанууд"`
}

tags := montag.ParseMonTags(Order{})
// Returns: [{JSONKey: "items", MonValue: "Бараанууд", IsArray: true, ArrayType: <string type>}]
```

### Skipping Fields

```go
type User struct {
    Name     string `json:"name" mon:"Нэр"`
    Password string `json:"password" mon:"-"`          // Skipped
    Internal string `json:"internal"`                   // Skipped (no mon tag)
}

tags := montag.ParseMonTags(User{})
// Returns: [{JSONKey: "name", MonValue: "Нэр"}]
```

### Pointer Support

```go
type Config struct {
    Setting string `json:"setting" mon:"Тохиргоо"`
}

config := &Config{}
tags := montag.ParseMonTags(config)
// Works with both pointers and values
```

## API Reference

### Types

#### MonTag

```go
type MonTag struct {
    JSONKey   string        // JSON field key
    MonValue  string        // Mongolian/custom value from mon tag
    IsArray   bool          // True if field is array/slice
    ArrayType reflect.Type  // Element type (if IsArray is true)
}
```

### Functions

#### ParseMonTags

```go
func ParseMonTags(s interface{}) []MonTag
```

Parses `mon` tags from a struct and returns ordered slice of MonTag entries.

**Parameters:**

- `s` - Struct or pointer to struct

**Returns:**

- Slice of `MonTag` entries in field order

**Panics:**

- If input is `nil`
- If input is not a struct or pointer to struct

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

MonTag Parser is designed for efficiency:

```
BenchmarkParseMonTags-8           500000    2400 ns/op
BenchmarkParseMonTagsPointer-8    500000    2450 ns/op
```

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
