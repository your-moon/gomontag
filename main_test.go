package gomontag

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
			result, err := ParseMonTags(tt.input)
			if err != nil {
				t.Fatalf("ParseMonTags() unexpected error: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(tt.expected))
			}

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
		_, err := ParseMonTags(nil)
		if err != ErrNilInput {
			t.Errorf("ParseMonTags() should return ErrNilInput, got %v", err)
		}
	})

	t.Run("non-struct input", func(t *testing.T) {
		_, err := ParseMonTags("not a struct")
		if err != ErrInvalidInput {
			t.Errorf("ParseMonTags() should return ErrInvalidInput, got %v", err)
		}
	})

	t.Run("primitive type", func(t *testing.T) {
		_, err := ParseMonTags(42)
		if err != ErrInvalidInput {
			t.Errorf("ParseMonTags() should return ErrInvalidInput, got %v", err)
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		var nilPtr *TestStruct
		_, err := ParseMonTags(nilPtr)
		if err != ErrNilInput {
			t.Errorf("ParseMonTags() should return ErrNilInput for nil pointer, got %v", err)
		}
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

	result, err := ParseMonTags(input)
	if err != nil {
		t.Fatalf("ParseMonTags() unexpected error: %v", err)
	}

	if len(result) != len(expected) {
		t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
	}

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
		_, _ = ParseMonTags(testStruct)
	}
}

// Test new helper methods
func TestMonTagsHelperMethods(t *testing.T) {
	type Address struct {
		Street string `json:"street" mon:"гудамж"`
		City   string `json:"city" mon:"хот"`
	}

	type User struct {
		Name      string    `json:"name" mon:"Нэр"`
		Email     string    `json:"email" mon:"Имэйл"`
		Addresses []Address `json:"addresses" mon:"Хаягууд"`
	}

	tags, err := ParseMonTags(User{})
	if err != nil {
		t.Fatalf("ParseMonTags() error: %v", err)
	}

	t.Run("ToMap", func(t *testing.T) {
		m := tags.ToMap()
		if m["name"] != "Нэр" {
			t.Errorf("ToMap()['name'] = %s, expected 'Нэр'", m["name"])
		}
		if m["email"] != "Имэйл" {
			t.Errorf("ToMap()['email'] = %s, expected 'Имэйл'", m["email"])
		}
	})

	t.Run("FindByJSONKey", func(t *testing.T) {
		tag := tags.FindByJSONKey("email")
		if tag == nil {
			t.Fatal("FindByJSONKey('email') returned nil")
		}
		if tag.MonValue != "Имэйл" {
			t.Errorf("FindByJSONKey('email').MonValue = %s, expected 'Имэйл'", tag.MonValue)
		}

		nilTag := tags.FindByJSONKey("nonexistent")
		if nilTag != nil {
			t.Error("FindByJSONKey('nonexistent') should return nil")
		}
	})

	t.Run("FindByMonValue", func(t *testing.T) {
		tag := tags.FindByMonValue("Нэр")
		if tag == nil {
			t.Fatal("FindByMonValue('Нэр') returned nil")
		}
		if tag.JSONKey != "name" {
			t.Errorf("FindByMonValue('Нэр').JSONKey = %s, expected 'name'", tag.JSONKey)
		}
	})

	t.Run("Arrays", func(t *testing.T) {
		arrays := tags.Arrays()
		if len(arrays) != 1 {
			t.Errorf("Arrays() returned %d items, expected 1", len(arrays))
		}
		if len(arrays) > 0 && arrays[0].JSONKey != "addresses" {
			t.Errorf("Arrays()[0].JSONKey = %s, expected 'addresses'", arrays[0].JSONKey)
		}
	})

	t.Run("Primitives", func(t *testing.T) {
		primitives := tags.Primitives()
		if len(primitives) != 2 {
			t.Errorf("Primitives() returned %d items, expected 2", len(primitives))
		}
	})

	t.Run("Nested", func(t *testing.T) {
		nested := tags.Nested()
		if len(nested) != 0 {
			t.Errorf("Nested() returned %d items, expected 0 for this struct", len(nested))
		}
	})
}

func TestParseMonTagsWithOptions(t *testing.T) {
	type CustomStruct struct {
		Name  string `json:"name" mon:"Нэр,required"`
		Email string `json:"email" mon:"Имэйл,required,trim"`
	}

	t.Run("custom separator", func(t *testing.T) {
		opts := Options{Separator: "/", TagName: "mon", UseJSONKey: true, FallbackToName: true}
		tags, err := ParseMonTagsWithOptions(CustomStruct{}, opts)
		if err != nil {
			t.Fatalf("ParseMonTagsWithOptions() error: %v", err)
		}

		if len(tags) != 2 {
			t.Errorf("Expected 2 tags, got %d", len(tags))
		}
	})

	t.Run("tag options parsing", func(t *testing.T) {
		tags, err := ParseMonTags(CustomStruct{})
		if err != nil {
			t.Fatalf("ParseMonTags() error: %v", err)
		}

		nameTag := tags.FindByJSONKey("name")
		if nameTag == nil {
			t.Fatal("Name tag not found")
		}
		if len(nameTag.Options) != 1 || nameTag.Options[0] != "required" {
			t.Errorf("Name tag options = %v, expected ['required']", nameTag.Options)
		}

		emailTag := tags.FindByJSONKey("email")
		if emailTag == nil {
			t.Fatal("Email tag not found")
		}
		if len(emailTag.Options) != 2 {
			t.Errorf("Email tag options length = %d, expected 2", len(emailTag.Options))
		}
	})

	t.Run("String method", func(t *testing.T) {
		tags, _ := ParseMonTags(CustomStruct{})
		str := tags[0].String()
		if str == "" {
			t.Error("String() returned empty string")
		}
	})
}

func TestListMonTags(t *testing.T) {
	type User struct {
		Name  string `json:"name" mon:"Нэр"`
		Email string `json:"email" mon:"Имэйл"`
		Phone string `json:"phone" mon:"Утас"`
	}

	t.Run("returns only mon values", func(t *testing.T) {
		values, err := ListMonTags(User{})
		if err != nil {
			t.Fatalf("ListMonTags() error: %v", err)
		}

		if len(values) != 3 {
			t.Errorf("Expected 3 values, got %d", len(values))
		}

		expected := []string{"Нэр", "Имэйл", "Утас"}
		for i, exp := range expected {
			if values[i] != exp {
				t.Errorf("values[%d] = %s, expected %s", i, values[i], exp)
			}
		}
	})

	t.Run("empty struct", func(t *testing.T) {
		type Empty struct{}
		values, err := ListMonTags(Empty{})
		if err != nil {
			t.Fatalf("ListMonTags() error: %v", err)
		}

		if len(values) != 0 {
			t.Errorf("Expected 0 values for empty struct, got %d", len(values))
		}
	})

	t.Run("with nested structs", func(t *testing.T) {
		type Address struct {
			Street string `json:"street" mon:"гудамж"`
			City   string `json:"city" mon:"хот"`
		}

		type Person struct {
			Name    string  `json:"name" mon:"Нэр"`
			Address Address `json:"address" mon:"Хаяг"`
		}

		values, err := ListMonTags(Person{})
		if err != nil {
			t.Fatalf("ListMonTags() error: %v", err)
		}

		if len(values) != 3 {
			t.Errorf("Expected 3 values, got %d", len(values))
		}

		// Check that nested values are included
		if values[0] != "Нэр" {
			t.Errorf("First value = %s, expected 'Нэр'", values[0])
		}
	})

	t.Run("error handling", func(t *testing.T) {
		_, err := ListMonTags(nil)
		if err != ErrNilInput {
			t.Errorf("Expected ErrNilInput, got %v", err)
		}

		_, err = ListMonTags("not a struct")
		if err != ErrInvalidInput {
			t.Errorf("Expected ErrInvalidInput, got %v", err)
		}
	})
}

func TestParseMonTagsWithFieldNames(t *testing.T) {
	type User struct {
		FirstName string `json:"first_name" mon:"Нэр"`
		LastName  string `json:"last_name" mon:"Овог"`
		Email     string `json:"email" mon:"Имэйл"`
	}

	t.Run("uses field names instead of json tags", func(t *testing.T) {
		tags, err := ParseMonTagsWithFieldNames(User{})
		if err != nil {
			t.Fatalf("ParseMonTagsWithFieldNames() error: %v", err)
		}

		if len(tags) != 3 {
			t.Errorf("Expected 3 tags, got %d", len(tags))
		}

		// Should use field names, not json tags
		if tags[0].JSONKey != "FirstName" {
			t.Errorf("Expected JSONKey 'FirstName', got '%s'", tags[0].JSONKey)
		}
		if tags[1].JSONKey != "LastName" {
			t.Errorf("Expected JSONKey 'LastName', got '%s'", tags[1].JSONKey)
		}
		if tags[2].JSONKey != "Email" {
			t.Errorf("Expected JSONKey 'Email', got '%s'", tags[2].JSONKey)
		}
	})

	t.Run("works without json tags", func(t *testing.T) {
		type NoJSON struct {
			Name  string `mon:"Нэр"`
			Age   int    `mon:"Нас"`
			Email string `mon:"Имэйл"`
		}

		tags, err := ParseMonTagsWithFieldNames(NoJSON{})
		if err != nil {
			t.Fatalf("ParseMonTagsWithFieldNames() error: %v", err)
		}

		if len(tags) != 3 {
			t.Errorf("Expected 3 tags, got %d", len(tags))
		}

		if tags[0].JSONKey != "Name" {
			t.Errorf("Expected JSONKey 'Name', got '%s'", tags[0].JSONKey)
		}
	})

	t.Run("compare both APIs", func(t *testing.T) {
		// With JSON tags
		jsonTags, _ := ParseMonTags(User{})
		fieldTags, _ := ParseMonTagsWithFieldNames(User{})

		if jsonTags[0].JSONKey == fieldTags[0].JSONKey {
			t.Error("Both APIs returned same key, expected difference")
		}

		// first_name vs FirstName
		if jsonTags[0].JSONKey != "first_name" {
			t.Errorf("ParseMonTags should return 'first_name', got '%s'", jsonTags[0].JSONKey)
		}
		if fieldTags[0].JSONKey != "FirstName" {
			t.Errorf("ParseMonTagsWithFieldNames should return 'FirstName', got '%s'", fieldTags[0].JSONKey)
		}

		// Both should have same MonValue
		if jsonTags[0].MonValue != fieldTags[0].MonValue {
			t.Error("MonValue should be same for both APIs")
		}
	})

	t.Run("nested structs with field names", func(t *testing.T) {
		type Address struct {
			Street string `json:"street_name" mon:"гудамж"`
			City   string `json:"city_name" mon:"хот"`
		}

		type Person struct {
			Name    string  `json:"person_name" mon:"Нэр"`
			Address Address `json:"address" mon:"Хаяг"`
		}

		tags, _ := ParseMonTagsWithFieldNames(Person{})

		// Should use field names with dots
		found := false
		for _, tag := range tags {
			if tag.JSONKey == "Address.Street" {
				found = true
				if tag.MonValue != "Хаяг.гудамж" {
					t.Errorf("Expected MonValue 'Хаяг.гудамж', got '%s'", tag.MonValue)
				}
			}
		}
		if !found {
			t.Error("Expected to find 'Address.Street' field")
		}
	})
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

	result, err := ParseMonTags(profile)
	if err != nil {
		t.Fatalf("ParseMonTags() error: %v", err)
	}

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

	result, err := ParseMonTags(profile)
	if err != nil {
		t.Fatalf("ParseMonTags() error: %v", err)
	}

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

		result, err := ParseMonTags(circular)
		if err != nil {
			t.Fatalf("ParseMonTags() error: %v", err)
		}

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

		result, err := ParseMonTags(user)
		if err != nil {
			t.Fatalf("ParseMonTags() error: %v", err)
		}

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
