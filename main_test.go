package montag

import (
	"testing"
)

// Test structs for different scenarios
type TestStruct struct {
	Field1 string `json:"field1" mon:"field1"`
	Field2 string `json:"field2" mon:"field2"`
	Field3 string `json:"field3" mon:"-"`
	Field4 string `json:"field4"`
	Field5 string `json:"field5" mon:"field5"`
}

type EmptyStruct struct{}

type NoMonTagsStruct struct {
	Field1 string
	Field2 int
	Field3 bool
}

type MixedTagsStruct struct {
	Field1 string `json:"field1" mon:"mon_field1"`
	Field2 int    `mon:"mon_field2" db:"field2"`
	Field3 bool   `mon:"-"`
	Field4 string `mon:""`
}

type NoJsonTagsStruct struct {
	Field1 string `mon:"mon_field1"`
	Field2 int    `mon:"mon_field2"`
	Field3 bool   `mon:"-"`
}

type NestedStruct struct {
	Inner TestStruct `json:"inner" mon:"inner"`
	Value string     `json:"value" mon:"value"`
}

type DeepNestedStruct struct {
	Inner TestStruct `json:"inner" mon:"Дотоод"`
	Value string     `json:"value" mon:"Утга"`
}

func TestParseMonTags(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected []MonTag
	}{
		{
			name: "basic struct with mon tags",
			input: TestStruct{
				Field1: "value1",
				Field2: "value2",
				Field3: "value3",
				Field4: "value4",
				Field5: "value5",
			},
			expected: []MonTag{
				{JSONKey: "field1", MonValue: "field1"},
				{JSONKey: "field2", MonValue: "field2"},
				{JSONKey: "field5", MonValue: "field5"},
			},
		},
		{
			name:     "empty struct",
			input:    EmptyStruct{},
			expected: []MonTag{},
		},
		{
			name: "struct with no mon tags",
			input: NoMonTagsStruct{
				Field1: "value1",
				Field2: 42,
				Field3: true,
			},
			expected: []MonTag{},
		},
		{
			name: "struct with mixed tags",
			input: MixedTagsStruct{
				Field1: "value1",
				Field2: 42,
				Field3: true,
				Field4: "value4",
			},
			expected: []MonTag{
				{JSONKey: "field1", MonValue: "mon_field1"},
				{JSONKey: "Field2", MonValue: "mon_field2"},
			},
		},
		{
			name: "pointer to struct",
			input: &TestStruct{
				Field1: "value1",
				Field2: "value2",
				Field3: "value3",
				Field4: "value4",
				Field5: "value5",
			},
			expected: []MonTag{
				{JSONKey: "field1", MonValue: "field1"},
				{JSONKey: "field2", MonValue: "field2"},
				{JSONKey: "field5", MonValue: "field5"},
			},
		},
		{
			name: "nested struct with mon tag on parent - should expand children",
			input: NestedStruct{
				Inner: TestStruct{
					Field1: "inner_value1",
					Field2: "inner_value2",
				},
				Value: "outer_value",
			},
			expected: []MonTag{
				{JSONKey: "inner.field1", MonValue: "inner.field1"},
				{JSONKey: "inner.field2", MonValue: "inner.field2"},
				{JSONKey: "inner.field5", MonValue: "inner.field5"},
				{JSONKey: "value", MonValue: "value"},
			},
		},
		{
			name: "nested struct with mon tag - hierarchical expansion",
			input: DeepNestedStruct{
				Inner: TestStruct{
					Field1: "inner_value1",
					Field2: "inner_value2",
				},
				Value: "outer_value",
			},
			expected: []MonTag{
				{JSONKey: "inner.field1", MonValue: "Дотоод.field1"},
				{JSONKey: "inner.field2", MonValue: "Дотоод.field2"},
				{JSONKey: "inner.field5", MonValue: "Дотоод.field5"},
				{JSONKey: "value", MonValue: "Утга"},
			},
		},
		{
			name: "struct with no JSON tags",
			input: NoJsonTagsStruct{
				Field1: "value1",
				Field2: 42,
				Field3: true,
			},
			expected: []MonTag{
				{JSONKey: "Field1", MonValue: "mon_field1"},
				{JSONKey: "Field2", MonValue: "mon_field2"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseMonTags(tt.input)

			if len(result) != len(tt.expected) {
				t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(tt.expected))
			}

			// Check each expected field in order
			for i, expected := range tt.expected {
				if i >= len(result) {
					t.Errorf("ParseMonTags() missing field %s", expected.JSONKey)
					continue
				}

				actual := result[i]
				if actual.JSONKey != expected.JSONKey {
					t.Errorf("ParseMonTags() field %d JSONKey = %s, expected %s", i, actual.JSONKey, expected.JSONKey)
				}
				if actual.MonValue != expected.MonValue {
					t.Errorf("ParseMonTags() field %s MonValue = %s, expected %s", actual.JSONKey, actual.MonValue, expected.MonValue)
				}
			}
		})
	}
}

func TestParseMonTagsEdgeCases(t *testing.T) {
	t.Run("nil input", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("ParseMonTags() should panic on nil input")
			}
		}()
		ParseMonTags(nil)
	})

	t.Run("non-struct input", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("ParseMonTags() should panic on non-struct input")
			}
		}()
		ParseMonTags("not a struct")
	})

	t.Run("primitive type", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("ParseMonTags() should panic on primitive type input")
			}
		}()
		ParseMonTags(42)
	})
}

func TestParseMonTagsSpecialTagValues(t *testing.T) {
	type SpecialTagsStruct struct {
		Field1 string `json:"field1" mon:""`
		Field2 string `json:"field2" mon:"-"`
		Field3 string `json:"field3" mon:"valid_tag"`
		Field4 string `json:"field4" mon:"tag with spaces"`
		Field5 string `json:"field5" mon:"tag-with-dashes"`
		Field6 string `json:"field6" mon:"tag_with_underscores"`
	}

	input := SpecialTagsStruct{
		Field1: "value1",
		Field2: "value2",
		Field3: "value3",
		Field4: "value4",
		Field5: "value5",
		Field6: "value6",
	}

	expected := []MonTag{
		{JSONKey: "field3", MonValue: "valid_tag"},
		{JSONKey: "field4", MonValue: "tag with spaces"},
		{JSONKey: "field5", MonValue: "tag-with-dashes"},
		{JSONKey: "field6", MonValue: "tag_with_underscores"},
	}

	result := ParseMonTags(input)

	if len(result) != len(expected) {
		t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
	}

	// Check each expected field in order
	for i, expectedField := range expected {
		if i >= len(result) {
			t.Errorf("ParseMonTags() missing field %s", expectedField.JSONKey)
			continue
		}

		actual := result[i]
		if actual.JSONKey != expectedField.JSONKey {
			t.Errorf("ParseMonTags() field %d JSONKey = %s, expected %s", i, actual.JSONKey, expectedField.JSONKey)
		}
		if actual.MonValue != expectedField.MonValue {
			t.Errorf("ParseMonTags() field %s MonValue = %s, expected %s", actual.JSONKey, actual.MonValue, expectedField.MonValue)
		}
	}
}

func BenchmarkParseMonTags(b *testing.B) {
	testStruct := TestStruct{
		Field1: "value1",
		Field2: "value2",
		Field3: "value3",
		Field4: "value4",
		Field5: "value5",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ParseMonTags(testStruct)
	}
}

func BenchmarkParseMonTagsPointer(b *testing.B) {
	testStruct := &TestStruct{
		Field1: "value1",
		Field2: "value2",
		Field3: "value3",
		Field4: "value4",
		Field5: "value5",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ParseMonTags(testStruct)
	}
}

// Test circular reference handling
type CircularStruct struct {
	Name     string           `json:"name" mon:"Нэр"`
	Value    string           `json:"value" mon:"Утга"`
	Parent   *CircularStruct  `json:"parent"`
	Children []CircularStruct `json:"children"`
}

type UserLikeStruct struct {
	Name     string          `json:"name" mon:"Нэр"`
	Modifier *UserLikeStruct `json:"modifier"`
	Creator  *UserLikeStruct `json:"creator"`
}

func TestParseMonTagsHierarchical(t *testing.T) {
	// Test case mimicking SupplierProfile with User
	type UserInfo struct {
		Email string `json:"email" mon:"имэйл"`
		Phone string `json:"phone" mon:"утас"`
		Name  string `json:"name" mon:"нэр"`
	}

	type SupplierProfile struct {
		CompanyName string    `json:"company_name" mon:"Компанийн нэр"`
		User        *UserInfo `json:"user" mon:"Нэвтрэх"`
		Status      string    `json:"status" mon:"Төлөв"`
	}

	profile := SupplierProfile{
		CompanyName: "Test Company",
		Status:      "active",
	}

	result := ParseMonTags(profile)

	expected := []MonTag{
		{JSONKey: "company_name", MonValue: "Компанийн нэр"},
		{JSONKey: "user.email", MonValue: "Нэвтрэх.имэйл"},
		{JSONKey: "user.phone", MonValue: "Нэвтрэх.утас"},
		{JSONKey: "user.name", MonValue: "Нэвтрэх.нэр"},
		{JSONKey: "status", MonValue: "Төлөв"},
	}

	if len(result) != len(expected) {
		t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		for i, r := range result {
			t.Logf("Result[%d]: JSONKey=%s, MonValue=%s", i, r.JSONKey, r.MonValue)
		}
	}

	for i, exp := range expected {
		if i >= len(result) {
			t.Errorf("ParseMonTags() missing field %s", exp.JSONKey)
			continue
		}
		if result[i].JSONKey != exp.JSONKey || result[i].MonValue != exp.MonValue {
			t.Errorf("ParseMonTags() field %d = {JSONKey: %s, MonValue: %s}, expected {JSONKey: %s, MonValue: %s}",
				i, result[i].JSONKey, result[i].MonValue, exp.JSONKey, exp.MonValue)
		}
	}
}

func TestParseMonTagsWithArrays(t *testing.T) {
	type Address struct {
		Street string `json:"street" mon:"гудамж"`
		City   string `json:"city" mon:"хот"`
	}

	type Profile struct {
		Name      string    `json:"name" mon:"Нэр"`
		Addresses []Address `json:"addresses" mon:"Хаягууд"`
		Email     string    `json:"email" mon:"Имэйл"`
	}

	profile := Profile{
		Name:  "Test",
		Email: "test@example.com",
	}

	result := ParseMonTags(profile)

	// Should have 3 entries: name, addresses (as array), email
	expected := []MonTag{
		{JSONKey: "name", MonValue: "Нэр", IsArray: false},
		{JSONKey: "addresses", MonValue: "Хаягууд", IsArray: true},
		{JSONKey: "email", MonValue: "Имэйл", IsArray: false},
	}

	if len(result) != len(expected) {
		t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		for i, r := range result {
			t.Logf("Result[%d]: JSONKey=%s, MonValue=%s, IsArray=%v", i, r.JSONKey, r.MonValue, r.IsArray)
		}
	}

	for i, exp := range expected {
		if i >= len(result) {
			t.Errorf("ParseMonTags() missing field %s", exp.JSONKey)
			continue
		}
		if result[i].JSONKey != exp.JSONKey {
			t.Errorf("Field %d: JSONKey = %s, expected %s", i, result[i].JSONKey, exp.JSONKey)
		}
		if result[i].MonValue != exp.MonValue {
			t.Errorf("Field %d: MonValue = %s, expected %s", i, result[i].MonValue, exp.MonValue)
		}
		if result[i].IsArray != exp.IsArray {
			t.Errorf("Field %d: IsArray = %v, expected %v", i, result[i].IsArray, exp.IsArray)
		}
		if exp.IsArray && result[i].ArrayType == nil {
			t.Errorf("Field %d: ArrayType is nil but IsArray is true", i)
		}
	}
}

func TestParseMonTagsCircularReference(t *testing.T) {
	t.Run("circular reference with pointer", func(t *testing.T) {
		circular := CircularStruct{
			Name:  "test",
			Value: "value",
		}

		result := ParseMonTags(circular)

		expected := []MonTag{
			{JSONKey: "name", MonValue: "Нэр"},
			{JSONKey: "value", MonValue: "Утга"},
		}

		if len(result) != len(expected) {
			t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		}

		for i, exp := range expected {
			if i >= len(result) {
				t.Errorf("ParseMonTags() missing field %s", exp.JSONKey)
				continue
			}
			if result[i].JSONKey != exp.JSONKey || result[i].MonValue != exp.MonValue {
				t.Errorf("ParseMonTags() field %d = %+v, expected %+v", i, result[i], exp)
			}
		}
	})

	t.Run("user-like circular reference", func(t *testing.T) {
		user := UserLikeStruct{
			Name: "test user",
		}

		result := ParseMonTags(user)

		expected := []MonTag{
			{JSONKey: "name", MonValue: "Нэр"},
		}

		if len(result) != len(expected) {
			t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		}

		for i, exp := range expected {
			if i >= len(result) {
				t.Errorf("ParseMonTags() missing field %s", exp.JSONKey)
				continue
			}
			if result[i].JSONKey != exp.JSONKey || result[i].MonValue != exp.MonValue {
				t.Errorf("ParseMonTags() field %d = %+v, expected %+v", i, result[i], exp)
			}
		}
	})
}
