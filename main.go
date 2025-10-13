// Copyright (c) 2025 Tech Partners Asia
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

// Package montag provides utilities for parsing custom struct tags.
// It extracts 'mon' tags from Go structs and maps them to JSON keys,
// enabling multi-language support and custom field mappings.
package montag

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

var (
	ErrInvalidInput = errors.New("input must be a struct or pointer to struct")
	ErrNilInput     = errors.New("input cannot be nil")
)

// MonTag represents a parsed mon tag with its corresponding JSON key.
// It supports both simple fields and complex types like arrays and nested structs.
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

// String returns a human-readable representation of the MonTag.
func (m MonTag) String() string {
	if m.IsArray {
		return fmt.Sprintf("%s (%s) -> %s [array of %v]", m.JSONKey, m.FieldName, m.MonValue, m.ArrayType)
	}
	return fmt.Sprintf("%s (%s) -> %s", m.JSONKey, m.FieldName, m.MonValue)
}

// MonTags is a collection of MonTag entries with helper methods.
type MonTags []MonTag

// ToMap converts the tag collection to a map of JSONKey -> MonValue.
func (tags MonTags) ToMap() map[string]string {
	result := make(map[string]string, len(tags))
	for _, tag := range tags {
		result[tag.JSONKey] = tag.MonValue
	}
	return result
}

// FindByJSONKey finds a tag by its JSON key.
func (tags MonTags) FindByJSONKey(key string) *MonTag {
	for i := range tags {
		if tags[i].JSONKey == key {
			return &tags[i]
		}
	}
	return nil
}

// FindByMonValue finds a tag by its mon value.
func (tags MonTags) FindByMonValue(value string) *MonTag {
	for i := range tags {
		if tags[i].MonValue == value {
			return &tags[i]
		}
	}
	return nil
}

// Arrays returns only array/slice fields.
func (tags MonTags) Arrays() MonTags {
	result := make(MonTags, 0)
	for _, tag := range tags {
		if tag.IsArray {
			result = append(result, tag)
		}
	}
	return result
}

// Primitives returns only non-array fields.
func (tags MonTags) Primitives() MonTags {
	result := make(MonTags, 0)
	for _, tag := range tags {
		if !tag.IsArray {
			result = append(result, tag)
		}
	}
	return result
}

// Nested returns only nested fields (containing dots in JSONKey).
func (tags MonTags) Nested() MonTags {
	result := make(MonTags, 0)
	for _, tag := range tags {
		if strings.Contains(tag.JSONKey, ".") {
			result = append(result, tag)
		}
	}
	return result
}

// Options configures the tag parsing behavior.
type Options struct {
	Separator      string
	TagName        string
	UseJSONKey     bool // If true, use json tag as key; if false, use field name
	FallbackToName bool // If true and json tag missing, use field name
}

// DefaultOptions returns the default parsing options.
// Uses JSON tags as keys, falls back to field names if JSON tag is missing.
func DefaultOptions() Options {
	return Options{
		Separator:      ".",
		TagName:        "mon",
		UseJSONKey:     true,
		FallbackToName: true,
	}
}

// FieldNameOptions returns options that always use struct field names as keys.
// Ignores JSON tags completely.
func FieldNameOptions() Options {
	return Options{
		Separator:      ".",
		TagName:        "mon",
		UseJSONKey:     false,
		FallbackToName: true,
	}
}

// ParseMonTags extracts mon tags from a struct and returns them in field order.
// Uses JSON tags as keys (falls back to field names if JSON tag is missing).
//
// Example:
//
//	type User struct {
//	    Name string `json:"name" mon:"Нэр"`
//	}
//	tags, err := ParseMonTags(User{})
//	// tags[0].JSONKey = "name"
func ParseMonTags(s interface{}) (MonTags, error) {
	return ParseMonTagsWithOptions(s, DefaultOptions())
}

// ParseMonTagsWithFieldNames extracts mon tags using struct field names as keys.
// JSON tags are ignored completely.
//
// Example:
//
//	type User struct {
//	    Name string `json:"name" mon:"Нэр"`
//	}
//	tags, err := ParseMonTagsWithFieldNames(User{})
//	// tags[0].JSONKey = "Name" (not "name")
func ParseMonTagsWithFieldNames(s interface{}) (MonTags, error) {
	return ParseMonTagsWithOptions(s, FieldNameOptions())
}

// ListMonTags extracts only the mon tag values as a simple string slice.
// Returns just the localized values without keys or metadata.
//
// Example:
//
//	type User struct {
//	    Name  string `json:"name" mon:"Нэр"`
//	    Email string `json:"email" mon:"Имэйл"`
//	}
//	values, err := ListMonTags(User{})
//	// values = ["Нэр", "Имэйл"]
func ListMonTags(s interface{}) ([]string, error) {
	tags, err := ParseMonTags(s)
	if err != nil {
		return nil, err
	}

	values := make([]string, len(tags))
	for i, tag := range tags {
		values[i] = tag.MonValue
	}
	return values, nil
}

// ParseMonTagsWithOptions extracts mon tags with custom options.
//
// The function processes both value and pointer types, handling nested structs
// with hierarchical notation. Fields without mon tags or marked with "-" are
// automatically skipped to prevent circular references.
//
// Parameters:
//   - s: A struct or pointer to struct to parse
//   - opts: Parsing options (separator, tag name)
//
// Returns:
//   - MonTags collection with helper methods
//   - Error if input is invalid
//
// Example:
//
//	opts := Options{Separator: "/", TagName: "mon"}
//	tags, err := ParseMonTagsWithOptions(User{}, opts)
func ParseMonTagsWithOptions(s interface{}, opts Options) (MonTags, error) {
	if s == nil {
		return nil, ErrNilInput
	}

	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	if t.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, ErrNilInput
		}
		t = t.Elem()
		v = v.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil, ErrInvalidInput
	}

	monTags := make(MonTags, 0, t.NumField())
	parseStructFields(t, v, "", "", &monTags, opts, 0)
	return monTags, nil
}

// parseStructFields recursively traverses struct fields and extracts mon tags.
func parseStructFields(t reflect.Type, v reflect.Value, jsonPrefix string, monPrefix string, monTags *MonTags, opts Options, depth int) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		monTag := field.Tag.Get(opts.TagName)
		jsonTag := field.Tag.Get("json")

		if jsonTag == "-" || monTag == "-" || monTag == "" {
			continue
		}

		monValue, tagOptions := parseTagValue(monTag)

		var key string
		if opts.UseJSONKey {
			key = extractJSONKey(jsonTag, field.Name, opts.FallbackToName)
		} else {
			key = field.Name
		}

		fullKey := buildFullKey(jsonPrefix, key, opts.Separator)
		fullMonValue := buildFullKey(monPrefix, monValue, opts.Separator)

		fieldType := field.Type

		if fieldType.Kind() == reflect.Slice || fieldType.Kind() == reflect.Array {
			elementType := fieldType.Elem()
			if elementType.Kind() == reflect.Ptr {
				elementType = elementType.Elem()
			}

			*monTags = append(*monTags, MonTag{
				JSONKey:    fullKey,
				MonValue:   fullMonValue,
				FieldName:  field.Name,
				FieldType:  fieldType,
				FieldIndex: i,
				IsArray:    true,
				ArrayType:  elementType,
				Options:    tagOptions,
			})
			continue
		}

		if fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}

		if fieldType.Kind() == reflect.Struct {
			zeroValue := reflect.New(fieldType).Elem()
			parseStructFields(fieldType, zeroValue, fullKey, fullMonValue, monTags, opts, depth+1)
		} else {
			*monTags = append(*monTags, MonTag{
				JSONKey:    fullKey,
				MonValue:   fullMonValue,
				FieldName:  field.Name,
				FieldType:  fieldType,
				FieldIndex: i,
				IsArray:    false,
				Options:    tagOptions,
			})
		}
	}
}

// parseTagValue extracts the main value and options from a tag.
// Example: "Нэр,required,trim" -> ("Нэр", ["required", "trim"])
func parseTagValue(tag string) (string, []string) {
	if tag == "" {
		return "", nil
	}

	parts := strings.Split(tag, ",")
	if len(parts) == 1 {
		return strings.TrimSpace(parts[0]), nil
	}

	value := strings.TrimSpace(parts[0])
	options := make([]string, 0, len(parts)-1)
	for i := 1; i < len(parts); i++ {
		if opt := strings.TrimSpace(parts[i]); opt != "" {
			options = append(options, opt)
		}
	}
	return value, options
}

// extractJSONKey parses the json struct tag and returns the key name.
func extractJSONKey(jsonTag, fieldName string, fallbackToName bool) string {
	if jsonTag == "" {
		if fallbackToName {
			return fieldName
		}
		return ""
	}

	if idx := strings.Index(jsonTag, ","); idx != -1 {
		return jsonTag[:idx]
	}
	return jsonTag
}

// buildFullKey creates a hierarchical path from prefix and key.
func buildFullKey(prefix, key, separator string) string {
	if prefix == "" {
		return key
	}
	return prefix + separator + key
}
