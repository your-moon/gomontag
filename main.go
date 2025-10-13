package montag

import (
	"reflect"
	"strings"
)

// MonTag represents a single mon tag entry with JSON key and Mongolian value
type MonTag struct {
	JSONKey   string
	MonValue  string
	IsArray   bool         // Indicates if this field is an array/slice
	ArrayType reflect.Type // Type of array elements (if IsArray is true)
}

// ParseMonTags parses the `mon` tag from a struct using JSON tag as key
// Returns an ordered slice of MonTag entries in struct field order
// Only processes fields with explicit mon tags, skipping nested structs without mon tags
// For nested structs with mon tags, creates hierarchical tags (e.g., "parent.child")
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

// parseStructFields parses struct fields and extracts mon tags
func parseStructFields(t reflect.Type, v reflect.Value, jsonPrefix string, monPrefix string, monTags *[]MonTag) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		monTag := field.Tag.Get("mon")
		jsonTag := field.Tag.Get("json")

		// Skip ignored fields
		if jsonTag == "-" || monTag == "-" {
			continue
		}

		// Skip fields without mon tags (prevents circular references)
		if monTag == "" {
			continue
		}

		// Extract JSON key
		jsonKey := extractJSONKey(jsonTag, field.Name)
		fullJSONKey := buildFullKey(jsonPrefix, jsonKey)
		fullMonValue := buildFullKey(monPrefix, monTag)

		fieldType := field.Type

		// Check if field is an array or slice
		if fieldType.Kind() == reflect.Slice || fieldType.Kind() == reflect.Array {
			elementType := fieldType.Elem()
			// Handle pointer to element type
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

		// Check if field is a pointer
		if fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}

		// If the field is a struct, recursively parse its fields
		if fieldType.Kind() == reflect.Struct {
			// Recursively parse nested struct with this mon tag as prefix
			zeroValue := reflect.New(fieldType).Elem()
			parseStructFields(fieldType, zeroValue, fullJSONKey, fullMonValue, monTags)
		} else {
			// Add leaf field
			*monTags = append(*monTags, MonTag{
				JSONKey:  fullJSONKey,
				MonValue: fullMonValue,
			})
		}
	}
}

// extractJSONKey extracts the JSON key from the json tag
func extractJSONKey(jsonTag, fieldName string) string {
	if jsonTag == "" {
		return fieldName
	}

	// Extract key before comma
	if idx := strings.Index(jsonTag, ","); idx != -1 {
		return jsonTag[:idx]
	}
	return jsonTag
}

// buildFullKey constructs the full key path with dot notation
func buildFullKey(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}
