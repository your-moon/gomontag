# gomontag - Examples

Practical examples of using the gomontag library.

## Two APIs - Choose Your Pairing Strategy

### API 1: Pair with JSON Tags (Default)

Best for JSON APIs, REST endpoints, database columns with snake_case naming.

```go
package main

import (
    "fmt"
    "github.com/your-moon/gomontag"
)

type Product struct {
    Name        string  `json:"product_name" mon:"Бараа нэр"`
    Price       float64 `json:"unit_price" mon:"Үнэ"`
    Description string  `json:"description" mon:"Тайлбар"`
}

func main() {
    tags, err := gomontag.ParseMonTags(Product{})
    if err != nil {
        panic(err)
    }

    for _, tag := range tags {
        fmt.Printf("%s -> %s\n", tag.JSONKey, tag.MonValue)
    }
    // Output:
    // product_name -> Бараа нэр
    // unit_price -> Үнэ
    // description -> Тайлбар
}
```

### API 2: Pair with Field Names

Best for internal operations, direct struct field access, Go-style naming.

```go
type Product struct {
    ProductName string  `json:"product_name" mon:"Бараа нэр"`
    UnitPrice   float64 `json:"unit_price" mon:"Үнэ"`
    Description string  `json:"description" mon:"Тайлбар"`
}

func main() {
    tags, err := gomontag.ParseMonTagsWithFieldNames(Product{})
    if err != nil {
        panic(err)
    }

    for _, tag := range tags {
        fmt.Printf("%s -> %s\n", tag.JSONKey, tag.MonValue)
    }
    // Output:
    // ProductName -> Бараа нэр (uses struct field name)
    // UnitPrice -> Үнэ
    // Description -> Тайлбар
}
```

### Comparison Side-by-Side

```go
type User struct {
    FirstName string `json:"first_name" mon:"Нэр"`
    LastName  string `json:"last_name" mon:"Овог"`
}

// API 1: JSON keys
jsonTags, _ := gomontag.ParseMonTags(User{})
fmt.Println(jsonTags[0].JSONKey) // "first_name"

// API 2: Field names
fieldTags, _ := gomontag.ParseMonTagsWithFieldNames(User{})
fmt.Println(fieldTags[0].JSONKey) // "FirstName"

// Both have same MonValue
fmt.Println(jsonTags[0].MonValue)  // "Нэр"
fmt.Println(fieldTags[0].MonValue) // "Нэр"
```

## List Only Tag Values

Simple API when you only need the localized values without keys.

```go
type Employee struct {
    ID       int    `json:"id" mon:"Дугаар"`
    Name     string `json:"name" mon:"Нэр"`
    Position string `json:"position" mon:"Албан тушаал"`
    Salary   int    `json:"salary" mon:"Цалин"`
}

// Get only the values
values, _ := gomontag.ListMonTags(Employee{})
// values = ["Дугаар", "Нэр", "Албан тушаал", "Цалин"]

// Use directly as CSV headers
csvHeaders := values
// ["Дугаар", "Нэр", "Албан тушаал", "Цалин"]

// Or dropdown options
for i, label := range values {
    fmt.Printf("Option %d: %s\n", i+1, label)
}
```

## Converting to Map for Quick Lookups

```go
type User struct {
    Name  string `json:"name" mon:"Нэр"`
    Email string `json:"email" mon:"Имэйл"`
    Phone string `json:"phone" mon:"Утас"`
}

tags, _ := gomontag.ParseMonTags(User{})
translations := tags.ToMap()

// Use for CSV headers, Excel exports, etc.
fmt.Println(translations["name"])  // "Нэр"
fmt.Println(translations["email"]) // "Имэйл"
```

## Finding Specific Tags

```go
tags, _ := gomontag.ParseMonTags(User{})

// Find by JSON key
emailTag := tags.FindByJSONKey("email")
if emailTag != nil {
    fmt.Println(emailTag.MonValue) // "Имэйл"
}

// Find by Mongolian value
nameTag := tags.FindByMonValue("Нэр")
if nameTag != nil {
    fmt.Println(nameTag.JSONKey) // "name"
}
```

## Working with Nested Structures

```go
type Address struct {
    Street  string `json:"street" mon:"гудамж"`
    City    string `json:"city" mon:"хот"`
    Country string `json:"country" mon:"улс"`
}

type Company struct {
    Name    string  `json:"name" mon:"Компанийн нэр"`
    Address Address `json:"address" mon:"Хаяг"`
    Active  bool    `json:"active" mon:"Идэвхитэй"`
}

tags, _ := gomontag.ParseMonTags(Company{})

// Filter only nested fields
nestedTags := tags.Nested()
for _, tag := range nestedTags {
    fmt.Printf("%s -> %s\n", tag.JSONKey, tag.MonValue)
    // address.street -> Хаяг.гудамж
    // address.city -> Хаяг.хот
    // address.country -> Хаяг.улс
}
```

## Custom Separator

```go
type Profile struct {
    User    User    `json:"user" mon:"Хэрэглэгч"`
    Address Address `json:"address" mon:"Хаяг"`
}

// Use forward slash instead of dot
opts := gomontag.Options{
    Separator: "/",
    TagName:   "mon",
}

tags, _ := gomontag.ParseMonTagsWithOptions(Profile{}, opts)
// Results: user/name -> Хэрэглэгч/Нэр
```

## Tag Options for Validation

```go
type RegisterForm struct {
    Username string `json:"username" mon:"Хэрэглэгчийн нэр,required,min:3"`
    Email    string `json:"email" mon:"Имэйл,required,email"`
    Password string `json:"password" mon:"Нууц үг,required,min:8"`
}

tags, _ := gomontag.ParseMonTags(RegisterForm{})

for _, tag := range tags {
    fmt.Printf("%s: %s - Options: %v\n",
        tag.JSONKey,
        tag.MonValue,
        tag.Options,
    )
}
// username: Хэрэглэгчийн нэр - Options: [required min:3]
// email: Имэйл - Options: [required email]
// password: Нууц үг - Options: [required min:8]
```

## Working with Arrays

```go
type Order struct {
    ID       string   `json:"id" mon:"Дугаар"`
    Items    []string `json:"items" mon:"Барааны жагсаалт"`
    Quantity int      `json:"quantity" mon:"Тоо ширхэг"`
}

tags, _ := gomontag.ParseMonTags(Order{})

// Get only array fields
arrayFields := tags.Arrays()
for _, tag := range arrayFields {
    fmt.Printf("%s is an array of %v\n", tag.JSONKey, tag.ArrayType)
}

// Get only primitive fields
primitives := tags.Primitives()
fmt.Printf("Found %d primitive fields\n", len(primitives))
```

## CSV Export with Localized Headers

```go
type Employee struct {
    ID       int    `json:"id" mon:"Дугаар"`
    Name     string `json:"name" mon:"Нэр"`
    Position string `json:"position" mon:"Албан тушаал"`
    Salary   int    `json:"salary" mon:"Цалин"`
}

func GenerateCSVHeaders() []string {
    tags, _ := gomontag.ParseMonTags(Employee{})
    headers := make([]string, len(tags))

    for i, tag := range tags {
        headers[i] = tag.MonValue
    }

    return headers
}

// Usage: ["Дугаар", "Нэр", "Албан тушаал", "Цалин"]
```

## Error Handling

```go
// Handle nil input
tags, err := gomontag.ParseMonTags(nil)
if err == gomontag.ErrNilInput {
    fmt.Println("Input cannot be nil")
}

// Handle non-struct input
tags, err = gomontag.ParseMonTags("not a struct")
if err == gomontag.ErrInvalidInput {
    fmt.Println("Input must be a struct")
}

// Handle nil pointer
var nilUser *User
tags, err = gomontag.ParseMonTags(nilUser)
if err == gomontag.ErrNilInput {
    fmt.Println("Pointer is nil")
}
```

## Debugging with String()

```go
tags, _ := gomontag.ParseMonTags(User{})

for _, tag := range tags {
    fmt.Println(tag.String())
}
// Output:
// name (Name) -> Нэр
// email (Email) -> Имэйл
// phone (Phone) -> Утас
```

## Real-World: API Documentation Generator

```go
type APIEndpoint struct {
    Path   string `json:"path" mon:"Замын хаяг"`
    Method string `json:"method" mon:"Арга"`
    Body   User   `json:"body" mon:"Өгөгдөл"`
}

func GenerateAPIDoc(endpoint interface{}) map[string]string {
    tags, err := gomontag.ParseMonTags(endpoint)
    if err != nil {
        return nil
    }

    return tags.ToMap()
}
```

## Real-World: Form Builder

```go
type ContactForm struct {
    Name    string `json:"name" mon:"Таны нэр,required"`
    Email   string `json:"email" mon:"Имэйл хаяг,required,email"`
    Message string `json:"message" mon:"Мессеж,required,min:10"`
}

func BuildFormFields() []FormField {
    tags, _ := gomontag.ParseMonTags(ContactForm{})
    fields := make([]FormField, len(tags))

    for i, tag := range tags {
        fields[i] = FormField{
            Name:     tag.JSONKey,
            Label:    tag.MonValue,
            Required: contains(tag.Options, "required"),
        }
    }

    return fields
}

type FormField struct {
    Name     string
    Label    string
    Required bool
}

func contains(slice []string, item string) bool {
    for _, s := range slice {
        if s == item {
            return true
        }
    }
    return false
}
```
