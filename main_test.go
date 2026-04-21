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
				{Key: "field1", MonValue: "field1"},
				{Key: "field2", MonValue: "field2"},
				{Key: "field5", MonValue: "field5"},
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
				{Key: "field1", MonValue: "mon_field1"},
				{Key: "Field2", MonValue: "mon_field2"},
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
				{Key: "field1", MonValue: "field1"},
				{Key: "field2", MonValue: "field2"},
				{Key: "field5", MonValue: "field5"},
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
				{Key: "inner.field1", MonValue: "inner.field1"},
				{Key: "inner.field2", MonValue: "inner.field2"},
				{Key: "inner.field5", MonValue: "inner.field5"},
				{Key: "value", MonValue: "value"},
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
				{Key: "inner.field1", MonValue: "Дотоод.field1"},
				{Key: "inner.field2", MonValue: "Дотоод.field2"},
				{Key: "inner.field5", MonValue: "Дотоод.field5"},
				{Key: "value", MonValue: "Утга"},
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
				{Key: "Field1", MonValue: "mon_field1"},
				{Key: "Field2", MonValue: "mon_field2"},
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
					t.Errorf("ParseMonTags() missing field %s", expected.Key)
					continue
				}

				actual := result[i]
				if actual.Key != expected.Key {
					t.Errorf("ParseMonTags() field %d Key = %s, expected %s", i, actual.Key, expected.Key)
				}
				if actual.MonValue != expected.MonValue {
					t.Errorf("ParseMonTags() field %s MonValue = %s, expected %s", actual.Key, actual.MonValue, expected.MonValue)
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
		{Key: "field3", MonValue: "valid_tag"},
		{Key: "field4", MonValue: "tag with spaces"},
		{Key: "field5", MonValue: "tag-with-dashes"},
		{Key: "field6", MonValue: "tag_with_underscores"},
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
			t.Errorf("ParseMonTags() missing field %s", expectedField.Key)
			continue
		}

		actual := result[i]
		if actual.Key != expectedField.Key {
			t.Errorf("ParseMonTags() field %d Key = %s, expected %s", i, actual.Key, expectedField.Key)
		}
		if actual.MonValue != expectedField.MonValue {
			t.Errorf("ParseMonTags() field %s MonValue = %s, expected %s", actual.Key, actual.MonValue, expectedField.MonValue)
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

	t.Run("FindByKey", func(t *testing.T) {
		tag := tags.FindByKey("email")
		if tag == nil {
			t.Fatal("FindByKey('email') returned nil")
		}
		if tag.MonValue != "Имэйл" {
			t.Errorf("FindByKey('email').MonValue = %s, expected 'Имэйл'", tag.MonValue)
		}

		nilTag := tags.FindByKey("nonexistent")
		if nilTag != nil {
			t.Error("FindByKey('nonexistent') should return nil")
		}
	})

	t.Run("FindByMonValue", func(t *testing.T) {
		tag := tags.FindByMonValue("Нэр")
		if tag == nil {
			t.Fatal("FindByMonValue('Нэр') returned nil")
		}
		if tag.Key != "name" {
			t.Errorf("FindByMonValue('Нэр').Key = %s, expected 'name'", tag.Key)
		}
	})

	t.Run("Arrays", func(t *testing.T) {
		arrays := tags.Arrays()
		if len(arrays) != 1 {
			t.Errorf("Arrays() returned %d items, expected 1", len(arrays))
		}
		if len(arrays) > 0 && arrays[0].Key != "addresses" {
			t.Errorf("Arrays()[0].Key = %s, expected 'addresses'", arrays[0].Key)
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

		nameTag := tags.FindByKey("name")
		if nameTag == nil {
			t.Fatal("Name tag not found")
		}
		if len(nameTag.Options) != 1 || nameTag.Options[0] != "required" {
			t.Errorf("Name tag options = %v, expected ['required']", nameTag.Options)
		}

		emailTag := tags.FindByKey("email")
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
		if tags[0].Key != "FirstName" {
			t.Errorf("Expected Key 'FirstName', got '%s'", tags[0].Key)
		}
		if tags[1].Key != "LastName" {
			t.Errorf("Expected Key 'LastName', got '%s'", tags[1].Key)
		}
		if tags[2].Key != "Email" {
			t.Errorf("Expected Key 'Email', got '%s'", tags[2].Key)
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

		if tags[0].Key != "Name" {
			t.Errorf("Expected Key 'Name', got '%s'", tags[0].Key)
		}
	})

	t.Run("compare both APIs", func(t *testing.T) {
		// With JSON tags
		jsonTags, _ := ParseMonTags(User{})
		fieldTags, _ := ParseMonTagsWithFieldNames(User{})

		if jsonTags[0].Key == fieldTags[0].Key {
			t.Error("Both APIs returned same key, expected difference")
		}

		// first_name vs FirstName
		if jsonTags[0].Key != "first_name" {
			t.Errorf("ParseMonTags should return 'first_name', got '%s'", jsonTags[0].Key)
		}
		if fieldTags[0].Key != "FirstName" {
			t.Errorf("ParseMonTagsWithFieldNames should return 'FirstName', got '%s'", fieldTags[0].Key)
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
			if tag.Key == "Address.Street" {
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
		{Key: "company_name", MonValue: "Компанийн нэр"},
		{Key: "user.email", MonValue: "Нэвтрэх.имэйл"},
		{Key: "user.phone", MonValue: "Нэвтрэх.утас"},
		{Key: "user.name", MonValue: "Нэвтрэх.нэр"},
		{Key: "status", MonValue: "Төлөв"},
	}

	if len(result) != len(expected) {
		t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		for i, r := range result {
			t.Logf("Result[%d]: Key=%s, MonValue=%s", i, r.Key, r.MonValue)
		}
	}

	for i, exp := range expected {
		if i >= len(result) {
			t.Errorf("ParseMonTags() missing field %s", exp.Key)
			continue
		}
		if result[i].Key != exp.Key || result[i].MonValue != exp.MonValue {
			t.Errorf("ParseMonTags() field %d = {Key: %s, MonValue: %s}, expected {Key: %s, MonValue: %s}",
				i, result[i].Key, result[i].MonValue, exp.Key, exp.MonValue)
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
		{Key: "name", MonValue: "Нэр", IsArray: false},
		{Key: "addresses", MonValue: "Хаягууд", IsArray: true},
		{Key: "email", MonValue: "Имэйл", IsArray: false},
	}

	if len(result) != len(expected) {
		t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		for i, r := range result {
			t.Logf("Result[%d]: Key=%s, MonValue=%s, IsArray=%v", i, r.Key, r.MonValue, r.IsArray)
		}
	}

	for i, exp := range expected {
		if i >= len(result) {
			t.Errorf("ParseMonTags() missing field %s", exp.Key)
			continue
		}
		if result[i].Key != exp.Key {
			t.Errorf("Field %d: Key = %s, expected %s", i, result[i].Key, exp.Key)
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
			{Key: "name", MonValue: "Нэр"},
			{Key: "value", MonValue: "Утга"},
		}

		if len(result) != len(expected) {
			t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		}

		for i, exp := range expected {
			if i >= len(result) {
				t.Errorf("ParseMonTags() missing field %s", exp.Key)
				continue
			}
			if result[i].Key != exp.Key || result[i].MonValue != exp.MonValue {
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
			{Key: "name", MonValue: "Нэр"},
		}

		if len(result) != len(expected) {
			t.Errorf("ParseMonTags() returned %d fields, expected %d", len(result), len(expected))
		}

		for i, exp := range expected {
			if i >= len(result) {
				t.Errorf("ParseMonTags() missing field %s", exp.Key)
				continue
			}
			if result[i].Key != exp.Key || result[i].MonValue != exp.MonValue {
				t.Errorf("ParseMonTags() field %d = %+v, expected %+v", i, result[i], exp)
			}
		}
	})

	t.Run("self-referential struct with mon tags", func(t *testing.T) {
		type SelfRef struct {
			Name string   `json:"name" mon:"Нэр"`
			Self *SelfRef `json:"self" mon:"Өөрөө"`
		}

		result, err := ParseMonTags(SelfRef{Name: "test"})
		if err != nil {
			t.Fatalf("ParseMonTags() error: %v", err)
		}

		if len(result) != 1 {
			t.Errorf("Expected 1 tag (cycle skipped), got %d", len(result))
			for i, r := range result {
				t.Logf("Result[%d]: Key=%s, MonValue=%s", i, r.Key, r.MonValue)
			}
		}
		if len(result) > 0 && result[0].Key != "name" {
			t.Errorf("Expected Key 'name', got '%s'", result[0].Key)
		}
	})

	t.Run("sibling fields of same type not skipped", func(t *testing.T) {
		type Info struct {
			Value string `json:"value" mon:"утга"`
		}
		type Parent struct {
			A Info `json:"a" mon:"А"`
			B Info `json:"b" mon:"Б"`
		}

		result, err := ParseMonTags(Parent{})
		if err != nil {
			t.Fatalf("ParseMonTags() error: %v", err)
		}

		if len(result) != 2 {
			t.Errorf("Expected 2 tags (both siblings), got %d", len(result))
		}
		if len(result) >= 2 {
			if result[0].Key != "a.value" {
				t.Errorf("Expected 'a.value', got '%s'", result[0].Key)
			}
			if result[1].Key != "b.value" {
				t.Errorf("Expected 'b.value', got '%s'", result[1].Key)
			}
		}
	})
}

func TestMaxDepth(t *testing.T) {
	type Level2 struct {
		Deep string `json:"deep" mon:"гүн"`
	}
	type Level1 struct {
		Inner Level2 `json:"inner" mon:"дотоод"`
		Value string `json:"value" mon:"утга"`
	}
	type Root struct {
		Child Level1 `json:"child" mon:"хүүхэд"`
		Name  string `json:"name" mon:"нэр"`
	}

	t.Run("default depth processes all levels", func(t *testing.T) {
		result, err := ParseMonTags(Root{})
		if err != nil {
			t.Fatalf("error: %v", err)
		}
		if len(result) != 3 {
			t.Errorf("Expected 3 tags, got %d", len(result))
			for i, r := range result {
				t.Logf("Result[%d]: Key=%s", i, r.Key)
			}
		}
	})

	t.Run("max depth 1 stops at root fields only", func(t *testing.T) {
		opts := Options{Separator: ".", TagName: "mon", UseJSONKey: true, FallbackToName: true, MaxDepth: 1}
		result, err := ParseMonTagsWithOptions(Root{}, opts)
		if err != nil {
			t.Fatalf("error: %v", err)
		}
		// depth=0 processes Root fields: Child (struct, recurse at depth=1 → blocked) and Name (leaf)
		if len(result) != 1 {
			t.Errorf("Expected 1 tag (only Name), got %d", len(result))
			for i, r := range result {
				t.Logf("Result[%d]: Key=%s", i, r.Key)
			}
		}
		if len(result) > 0 && result[0].Key != "name" {
			t.Errorf("Expected Key 'name', got '%s'", result[0].Key)
		}
	})

	t.Run("max depth 2 stops at level 1", func(t *testing.T) {
		opts := Options{Separator: ".", TagName: "mon", UseJSONKey: true, FallbackToName: true, MaxDepth: 2}
		result, err := ParseMonTagsWithOptions(Root{}, opts)
		if err != nil {
			t.Fatalf("error: %v", err)
		}
		// depth=0: Root fields → Child recurses at depth=1, Name added
		// depth=1: Level1 fields → Inner recurses at depth=2 → blocked, Value added
		if len(result) != 2 {
			t.Errorf("Expected 2 tags (child.value + name), got %d", len(result))
			for i, r := range result {
				t.Logf("Result[%d]: Key=%s", i, r.Key)
			}
		}
	})
}

func TestEmptyKeySkipped(t *testing.T) {
	type NoFallback struct {
		Named   string `json:"named" mon:"нэртэй"`
		NoJSON  string `mon:"json_байхгүй"`
		HasJSON string `json:"has_json" mon:"json_тэй"`
	}

	opts := Options{Separator: ".", TagName: "mon", UseJSONKey: true, FallbackToName: false}
	result, err := ParseMonTagsWithOptions(NoFallback{}, opts)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	// NoJSON field has no json tag and FallbackToName=false → empty key → skipped
	if len(result) != 2 {
		t.Errorf("Expected 2 tags (empty key skipped), got %d", len(result))
		for i, r := range result {
			t.Logf("Result[%d]: Key=%s", i, r.Key)
		}
	}
	if len(result) >= 1 && result[0].Key != "named" {
		t.Errorf("Expected 'named', got '%s'", result[0].Key)
	}
	if len(result) >= 2 && result[1].Key != "has_json" {
		t.Errorf("Expected 'has_json', got '%s'", result[1].Key)
	}
}

func TestJSONDashWithMonTag(t *testing.T) {
	type Mixed struct {
		Visible string `json:"visible" mon:"харагдана"`
		Hidden  string `json:"-" mon:"нуугдсан"`
		AlsoVis string `json:"also" mon:"бас"`
	}

	result, err := ParseMonTags(Mixed{})
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	// json:"-" fields skipped even when mon tag present
	if len(result) != 2 {
		t.Errorf("Expected 2 tags (json:'-' skipped), got %d", len(result))
	}
	if len(result) >= 1 && result[0].Key != "visible" {
		t.Errorf("Expected 'visible', got '%s'", result[0].Key)
	}
	if len(result) >= 2 && result[1].Key != "also" {
		t.Errorf("Expected 'also', got '%s'", result[1].Key)
	}
}
