package network

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func TestValidateDto(t *testing.T) {
	type TestStruct struct {
		Name  string `json:"name" validate:"required,min=3"`
		Email string `json:"email" validate:"required,email"`
		Age   int    `json:"age" validate:"gte=18"`
	}

	t.Run("should validate valid struct successfully", func(t *testing.T) {
		data := &TestStruct{
			Name:  "John Doe",
			Email: "john@example.com",
			Age:   25,
		}

		result, err := ValidateDto(data)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, data, result)
	})

	t.Run("should return error for required field", func(t *testing.T) {
		data := &TestStruct{
			Name:  "",
			Email: "john@example.com",
			Age:   25,
		}

		result, err := ValidateDto(data)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "name")
	})

	t.Run("should return error for invalid email", func(t *testing.T) {
		data := &TestStruct{
			Name:  "John Doe",
			Email: "invalid-email",
			Age:   25,
		}

		result, err := ValidateDto(data)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "email")
	})

	t.Run("should return error for age validation", func(t *testing.T) {
		data := &TestStruct{
			Name:  "John Doe",
			Email: "john@example.com",
			Age:   17,
		}

		result, err := ValidateDto(data)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "age")
	})

	t.Run("should return error for multiple validation failures", func(t *testing.T) {
		data := &TestStruct{
			Name:  "Jo",
			Email: "invalid",
			Age:   17,
		}

		result, err := ValidateDto(data)
		assert.Error(t, err)
		assert.NotNil(t, result)
		// Should contain multiple error messages
		assert.Contains(t, err.Error(), "name")
		assert.Contains(t, err.Error(), "email")
		assert.Contains(t, err.Error(), "age")
	})

	t.Run("should return error for nil pointer", func(t *testing.T) {
		var data *TestStruct

		_, err := ValidateDto(data)
		assert.Error(t, err)
		assert.Equal(t, "invalid payload for validation", err.Error())
	})

	t.Run("should return error for non-pointer value", func(t *testing.T) {
		data := TestStruct{
			Name:  "John Doe",
			Email: "john@example.com",
			Age:   25,
		}

		d, err := ValidateDto(&data)
		assert.Nil(t, err)
		assert.Equal(t, data, *d)
	})

	t.Run("should return error for non-struct pointer", func(t *testing.T) {
		data := new(string)
		*data = "test"

		_, err := ValidateDto(data)
		assert.Error(t, err)
		assert.Equal(t, "only struct payloads are valid for validation", err.Error())
	})
}

func TestValidateDto_WithDto(t *testing.T) {
	t.Run("should return unwrapped value for Dto interface", func(t *testing.T) {
		data := MockDto{
			Field: "test value",
		}

		d, err := ValidateDto(&data)
		assert.NoError(t, err)
		assert.NotNil(t, d)
		assert.Equal(t, data, *d)
	})

	t.Run("should validate and return error for invalid Dto", func(t *testing.T) {
		data := MockDto{
			Field: "t", // Too short, min=2
		}

		d, err := ValidateDto(&data)
		assert.Error(t, err)
		assert.NotNil(t, d)
		assert.Contains(t, err.Error(), "field")
	})
}

func TestValidateDto_WithDtoV(t *testing.T) {
	t.Run("should use custom ValidateErrors for DtoV", func(t *testing.T) {
		data := MockDtoV{
			Field: "t", // Too short, min=2
		}

		d, err := ValidateDto(&data)
		assert.Error(t, err)
		assert.NotNil(t, d)
		assert.Contains(t, err.Error(), "field")
	})

	t.Run("should return unwrapped value for valid DtoV", func(t *testing.T) {
		data := MockDtoV{
			Field: "valid value",
		}

		d, err := ValidateDto(&data)
		assert.NoError(t, err)
		assert.NotNil(t, d)
		assert.Equal(t, data, *d)
	})
}

func TestProcessErrors(t *testing.T) {
	type TestStruct struct {
		Name string `json:"name" validate:"required,min=3"`
		Age  int    `json:"age" validate:"gte=18"`
	}

	t.Run("should format validation errors", func(t *testing.T) {
		data := &TestStruct{
			Name: "ab",
			Age:  17,
		}

		v := validator.New()
		v.RegisterTagNameFunc(CustomTagNameFunc())
		validationErr := v.Struct(data)

		err := processErrors(data, validationErr)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "name")
		assert.Contains(t, err.Error(), "age")
		// Should be comma-separated
		assert.Contains(t, err.Error(), ",")
	})

	t.Run("should return non-validation errors as-is", func(t *testing.T) {
		data := &TestStruct{}
		customErr := errors.New("custom error")

		err := processErrors(data, customErr)
		assert.Error(t, err)
		assert.Equal(t, "custom error", err.Error())
	})

	t.Run("should handle DtoV custom validation errors", func(t *testing.T) {
		data := &MockDtoV{
			Field: "a", // Too short
		}

		v := validator.New()
		v.RegisterTagNameFunc(CustomTagNameFunc())
		validationErr := v.Struct(data)

		err := processErrors(data, validationErr)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "field")
	})

	t.Run("should trim trailing separator from error message", func(t *testing.T) {
		data := &TestStruct{
			Name: "ab",
		}

		v := validator.New()
		v.RegisterTagNameFunc(CustomTagNameFunc())
		validationErr := v.Struct(data)

		err := processErrors(data, validationErr)
		assert.Error(t, err)
		errorMsg := err.Error()
		// Should not end with ", "
		assert.NotContains(t, errorMsg[len(errorMsg)-2:], ", ")
	})
}

func TestValidateDto_ComplexScenarios(t *testing.T) {
	type NestedStruct struct {
		City    string `json:"city" validate:"required"`
		Country string `json:"country" validate:"required"`
	}

	type ComplexStruct struct {
		Name    string        `json:"name" validate:"required,min=3,max=50"`
		Email   string        `json:"email" validate:"required,email"`
		Age     int           `json:"age" validate:"required,gte=18,lte=100"`
		Address *NestedStruct `json:"address" validate:"required"`
	}

	t.Run("should validate nested structs", func(t *testing.T) {
		data := &ComplexStruct{
			Name:  "John Doe",
			Email: "john@example.com",
			Age:   30,
			Address: &NestedStruct{
				City:    "New York",
				Country: "USA",
			},
		}

		result, err := ValidateDto(data)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should catch nested validation errors", func(t *testing.T) {
		data := &ComplexStruct{
			Name:  "John Doe",
			Email: "john@example.com",
			Age:   30,
			Address: &NestedStruct{
				City:    "", // Missing required field
				Country: "USA",
			},
		}

		result, err := ValidateDto(data)
		assert.Error(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should handle nil nested struct", func(t *testing.T) {
		data := &ComplexStruct{
			Name:    "John Doe",
			Email:   "john@example.com",
			Age:     30,
			Address: nil, // Required but nil
		}

		result, err := ValidateDto(data)
		assert.Error(t, err)
		assert.NotNil(t, result)
	})
}

func TestValidateDto_EdgeCases(t *testing.T) {
	type EmptyStruct struct{}

	t.Run("should validate empty struct without errors", func(t *testing.T) {
		data := &EmptyStruct{}

		result, err := ValidateDto(data)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	type NoValidationStruct struct {
		Name  string
		Value int
	}

	t.Run("should validate struct without validation tags", func(t *testing.T) {
		data := &NoValidationStruct{
			Name:  "test",
			Value: 123,
		}

		result, err := ValidateDto(data)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should validate arrays", func(t *testing.T) {
		data := &NoValidationStruct{
			Name:  "test",
			Value: 123,
		}

		arr := []*NoValidationStruct{data, data}

		result, err := ValidateDto(&arr)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestValidateDto_SliceValidation(t *testing.T) {
	type TestItem struct {
		Name  string `json:"name" validate:"required,min=3"`
		Email string `json:"email" validate:"required,email"`
		Age   int    `json:"age" validate:"gte=18"`
	}

	t.Run("should validate valid struct pointer slice", func(t *testing.T) {
		items := []*TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jane Smith",
				Email: "jane@example.com",
				Age:   30,
			},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid struct value slice", func(t *testing.T) {
		items := []TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jane Smith",
				Email: "jane@example.com",
				Age:   30,
			},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should return error with position prefix for invalid struct pointer slice items", func(t *testing.T) {
		items := []*TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jo",
				Email: "invalid-email",
				Age:   17,
			},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1].name")
		assert.Contains(t, err.Error(), "[1].email")
		assert.Contains(t, err.Error(), "[1].age")
	})

	t.Run("should return error with position prefix for invalid struct value slice items", func(t *testing.T) {
		items := []TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jo",
				Email: "invalid-email",
				Age:   17,
			},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1].name")
		assert.Contains(t, err.Error(), "[1].email")
		assert.Contains(t, err.Error(), "[1].age")
	})

	t.Run("should return errors with position prefix for multiple invalid items", func(t *testing.T) {
		items := []*TestItem{
			{
				Name:  "Jo",
				Email: "invalid-email",
				Age:   17,
			},
			{
				Name:  "",
				Email: "jane@example.com",
				Age:   16,
			},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[0].name")
		assert.Contains(t, err.Error(), "[0].email")
		assert.Contains(t, err.Error(), "[0].age")
		assert.Contains(t, err.Error(), "[1].name")
		assert.Contains(t, err.Error(), "[1].age")
	})

	t.Run("should return error for nil element in struct pointer slice", func(t *testing.T) {
		items := []*TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			nil,
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1]: element is nil")
	})

	t.Run("should skip validation for non-struct pointer slice", func(t *testing.T) {
		items := []*string{
			stringPtr("test"),
			stringPtr("another"),
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should skip validation for non-struct value slice", func(t *testing.T) {
		items := []string{"test", "another"}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should skip validation for empty slice", func(t *testing.T) {
		var items []*TestItem

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestValidateDto_ArrayValidation(t *testing.T) {
	type TestItem struct {
		Name  string `json:"name" validate:"required,min=3"`
		Email string `json:"email" validate:"required,email"`
		Age   int    `json:"age" validate:"gte=18"`
	}

	t.Run("should validate valid struct pointer array", func(t *testing.T) {
		items := [2]*TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jane Smith",
				Email: "jane@example.com",
				Age:   30,
			},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid struct value array", func(t *testing.T) {
		items := [2]TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jane Smith",
				Email: "jane@example.com",
				Age:   30,
			},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should return error with position prefix for invalid struct pointer array items", func(t *testing.T) {
		items := [2]*TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jo",
				Email: "invalid-email",
				Age:   17,
			},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1].name")
		assert.Contains(t, err.Error(), "[1].email")
		assert.Contains(t, err.Error(), "[1].age")
	})

	t.Run("should return error with position prefix for invalid struct value array items", func(t *testing.T) {
		items := [2]TestItem{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			{
				Name:  "Jo",
				Email: "invalid-email",
				Age:   17,
			},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1].name")
		assert.Contains(t, err.Error(), "[1].email")
		assert.Contains(t, err.Error(), "[1].age")
	})

	t.Run("should skip validation for non-struct pointer array", func(t *testing.T) {
		items := [2]*string{
			stringPtr("test"),
			stringPtr("another"),
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should skip validation for non-struct value array", func(t *testing.T) {
		items := [2]string{"test", "another"}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestValidateDto_MapValidation(t *testing.T) {
	type TestItem struct {
		Name  string `json:"name" validate:"required,min=3"`
		Email string `json:"email" validate:"required,email"`
		Age   int    `json:"age" validate:"gte=18"`
	}

	t.Run("should validate valid struct pointer map", func(t *testing.T) {
		items := map[string]*TestItem{
			"user1": {
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			"user2": {
				Name:  "Jane Smith",
				Email: "jane@example.com",
				Age:   30,
			},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid struct value map", func(t *testing.T) {
		items := map[string]TestItem{
			"user1": {
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			"user2": {
				Name:  "Jane Smith",
				Email: "jane@example.com",
				Age:   30,
			},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should return error with key prefix for invalid struct pointer map items", func(t *testing.T) {
		items := map[string]*TestItem{
			"user1": {
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			"user2": {
				Name:  "Jo",
				Email: "invalid-email",
				Age:   17,
			},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"user2\"].name")
		assert.Contains(t, err.Error(), "[\"user2\"].email")
		assert.Contains(t, err.Error(), "[\"user2\"].age")
	})

	t.Run("should return error with key prefix for invalid struct value map items", func(t *testing.T) {
		items := map[string]TestItem{
			"user1": {
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			"user2": {
				Name:  "Jo",
				Email: "invalid-email",
				Age:   17,
			},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"user2\"].name")
		assert.Contains(t, err.Error(), "[\"user2\"].email")
		assert.Contains(t, err.Error(), "[\"user2\"].age")
	})

	t.Run("should return error for nil element in struct pointer map", func(t *testing.T) {
		items := map[string]*TestItem{
			"user1": {
				Name:  "John Doe",
				Email: "john@example.com",
				Age:   25,
			},
			"user2": nil,
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"user2\"]: element is nil")
	})

	t.Run("should skip validation for non-struct pointer map", func(t *testing.T) {
		items := map[string]*string{
			"key1": stringPtr("test"),
			"key2": stringPtr("another"),
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should skip validation for non-struct value map", func(t *testing.T) {
		items := map[string]string{
			"key1": "test",
			"key2": "another",
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should skip validation for empty map", func(t *testing.T) {
		var items map[string]*TestItem

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})
}

func TestValidateDto_NestedStructures(t *testing.T) {
	type Address struct {
		City    string `json:"city" validate:"required"`
		Country string `json:"country" validate:"required"`
	}

	type User struct {
		Name    string   `json:"name" validate:"required,min=3"`
		Email   string   `json:"email" validate:"required,email"`
		Address *Address `json:"address" validate:"required"`
	}

	t.Run("should validate nested struct in slice", func(t *testing.T) {
		users := []*User{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Address: &Address{
					City:    "New York",
					Country: "USA",
				},
			},
		}

		result, err := ValidateDto(&users)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should return error for invalid nested struct in slice", func(t *testing.T) {
		users := []*User{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Address: &Address{
					City:    "",
					Country: "USA",
				},
			},
		}

		result, err := ValidateDto(&users)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[0].address.city")
	})

	t.Run("should validate nested struct in array", func(t *testing.T) {
		users := [1]*User{
			{
				Name:  "John Doe",
				Email: "john@example.com",
				Address: &Address{
					City:    "New York",
					Country: "USA",
				},
			},
		}

		result, err := ValidateDto(&users)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should validate nested struct in map", func(t *testing.T) {
		users := map[string]*User{
			"user1": {
				Name:  "John Doe",
				Email: "john@example.com",
				Address: &Address{
					City:    "New York",
					Country: "USA",
				},
			},
		}

		result, err := ValidateDto(&users)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("should return error for invalid nested struct in map", func(t *testing.T) {
		users := map[string]*User{
			"user1": {
				Name:  "John Doe",
				Email: "john@example.com",
				Address: &Address{
					City:    "",
					Country: "USA",
				},
			},
		}

		result, err := ValidateDto(&users)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"user1\"].address.city")
	})
}

func TestValidateDto_DtoImplementations(t *testing.T) {
	t.Run("should validate valid []MockDto (Dto value slice)", func(t *testing.T) {
		items := []MockDto{
			{Field: "test1"},
			{Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid []*MockDto (Dto pointer slice)", func(t *testing.T) {
		items := []*MockDto{
			{Field: "test1"},
			{Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid map[string]MockDto (Dto value map)", func(t *testing.T) {
		items := map[string]MockDto{
			"key1": {Field: "test1"},
			"key2": {Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid map[string]*MockDto (Dto pointer map)", func(t *testing.T) {
		items := map[string]*MockDto{
			"key1": {Field: "test1"},
			"key2": {Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should return error for invalid []MockDto elements", func(t *testing.T) {
		items := []MockDto{
			{Field: "valid"},
			{Field: ""},
			{Field: "a"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1].field")
		assert.Contains(t, err.Error(), "[2].field")
	})

	t.Run("should return error for invalid []*MockDto elements", func(t *testing.T) {
		items := []*MockDto{
			{Field: "valid"},
			{Field: ""},
			{Field: "a"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1].field")
		assert.Contains(t, err.Error(), "[2].field")
	})

	t.Run("should return error for invalid map[string]MockDto elements", func(t *testing.T) {
		items := map[string]MockDto{
			"key1": {Field: "valid"},
			"key2": {Field: ""},
			"key3": {Field: "a"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"key2\"].field")
		assert.Contains(t, err.Error(), "[\"key3\"].field")
	})

	t.Run("should return error for invalid map[string]*MockDto elements", func(t *testing.T) {
		items := map[string]*MockDto{
			"key1": {Field: "valid"},
			"key2": {Field: ""},
			"key3": {Field: "a"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"key2\"].field")
		assert.Contains(t, err.Error(), "[\"key3\"].field")
	})
}

func TestValidateDto_DtoVImplementations(t *testing.T) {
	t.Run("should validate valid []MockDtoV (DtoV value slice)", func(t *testing.T) {
		items := []MockDtoV{
			{Field: "test1"},
			{Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid []*MockDtoV (DtoV pointer slice)", func(t *testing.T) {
		items := []*MockDtoV{
			{Field: "test1"},
			{Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid map[string]MockDtoV (DtoV value map)", func(t *testing.T) {
		items := map[string]MockDtoV{
			"key1": {Field: "test1"},
			"key2": {Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should validate valid map[string]*MockDtoV (DtoV pointer map)", func(t *testing.T) {
		items := map[string]*MockDtoV{
			"key1": {Field: "test1"},
			"key2": {Field: "test2"},
		}

		result, err := ValidateDto(&items)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, items, *result)
	})

	t.Run("should return error for invalid []*MockDtoV elements", func(t *testing.T) {
		items := []*MockDtoV{
			{Field: "valid"},
			{Field: ""},
			{Field: "a"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[1]: field")
		assert.Contains(t, err.Error(), "[2]: field")
	})

	t.Run("should return error for invalid map[string]*MockDtoV elements", func(t *testing.T) {
		items := map[string]*MockDtoV{
			"key1": {Field: "valid"},
			"key2": {Field: ""},
			"key3": {Field: "a"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"key2\"]: field")
		assert.Contains(t, err.Error(), "[\"key3\"]: field")
	})
}

func TestValidateDto_MapNilPointers(t *testing.T) {
	type TestItem struct {
		Name string `json:"name" validate:"required,min=3"`
	}

	t.Run("should return error for nil pointer in map[string]*struct", func(t *testing.T) {
		items := map[string]*TestItem{
			"user1": {Name: "John"},
			"user2": nil,
			"user3": {Name: "Jane"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"user2\"]: element is nil")
	})

	t.Run("should return error for nil pointer in map[string]*MockDto", func(t *testing.T) {
		items := map[string]*MockDto{
			"key1": {Field: "valid"},
			"key2": nil,
			"key3": {Field: "test"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"key2\"]: element is nil")
	})

	t.Run("should return error for multiple nil pointers in map", func(t *testing.T) {
		items := map[string]*MockDto{
			"key1": {Field: "valid"},
			"key2": nil,
			"key3": nil,
			"key4": {Field: "test"},
		}

		result, err := ValidateDto(&items)
		assert.Error(t, err)
		assert.NotNil(t, result)
		assert.Contains(t, err.Error(), "[\"key2\"]: element is nil")
		assert.Contains(t, err.Error(), "[\"key3\"]: element is nil")
	})
}

func stringPtr(s string) *string {
	return &s
}
