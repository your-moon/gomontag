// Copyright (c) 2025 Tech Partners Asia
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

// Package montag provides utilities for parsing custom struct tags.
// It extracts 'mon' tags from Go structs and maps them to JSON keys,
// enabling multi-language support and custom field mappings.
package montag

import (
	"reflect"
	"strings"
)

// MonTag represents a parsed mon tag with its corresponding JSON key.
// It supports both simple fields and complex types like arrays and nested structs.
type MonTag struct {
	JSONKey   string
	MonValue  string
	IsArray   bool
	ArrayType reflect.Type
}

// ParseMonTags extracts mon tags from a struct and returns them in field order.
//
// The function processes both value and pointer types, handling nested structs
// with hierarchical dot notation (e.g., "parent.child"). Fields without mon tags
// or marked with "-" are automatically skipped to prevent circular references.
//
// Parameters:
//   - s: A struct or pointer to struct to parse
//
// Returns:
//   - A slice of MonTag entries preserving the original field order
//
// Example:
//
//	type User struct {
//	    Name string `json:"name" mon:"Нэр"`
//	}
//	tags := ParseMonTags(User{})
func ParseMonTags(s interface{}) []MonTag {
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
		v = v.Elem()
	}

	var monTags []MonTag
	parseStructFields(t, v, "", "", &monTags)
	return monTags
}

// parseStructFields recursively traverses struct fields and extracts mon tags.
func parseStructFields(t reflect.Type, v reflect.Value, jsonPrefix string, monPrefix string, monTags *[]MonTag) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		monTag := field.Tag.Get("mon")
		jsonTag := field.Tag.Get("json")

		if jsonTag == "-" || monTag == "-" || monTag == "" {
			continue
		}

		jsonKey := extractJSONKey(jsonTag, field.Name)
		fullJSONKey := buildFullKey(jsonPrefix, jsonKey)
		fullMonValue := buildFullKey(monPrefix, monTag)

		fieldType := field.Type

		if fieldType.Kind() == reflect.Slice || fieldType.Kind() == reflect.Array {
			elementType := fieldType.Elem()
			if elementType.Kind() == reflect.Ptr {
				elementType = elementType.Elem()
			}

			*monTags = append(*monTags, MonTag{
				JSONKey:   fullJSONKey,
				MonValue:  fullMonValue,
				IsArray:   true,
				ArrayType: elementType,
			})
			continue
		}

		if fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}

		if fieldType.Kind() == reflect.Struct {
			zeroValue := reflect.New(fieldType).Elem()
			parseStructFields(fieldType, zeroValue, fullJSONKey, fullMonValue, monTags)
		} else {
			*monTags = append(*monTags, MonTag{
				JSONKey:  fullJSONKey,
				MonValue: fullMonValue,
			})
		}
	}
}

// extractJSONKey parses the json struct tag and returns the key name.
// Falls back to the field name if no json tag is present.
func extractJSONKey(jsonTag, fieldName string) string {
	if jsonTag == "" {
		return fieldName
	}

	if idx := strings.Index(jsonTag, ","); idx != -1 {
		return jsonTag[:idx]
	}
	return jsonTag
}

// buildFullKey creates a dot-notated path from prefix and key.
func buildFullKey(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}
