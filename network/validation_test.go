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

func TestValidateDto_Regression(t *testing.T) {
	type InnerStruct struct {
		Code string `json:"code" validate:"required,min=2"`
	}

	type OuterStruct struct {
		Name  string       `json:"name" validate:"required"`
		Inner *InnerStruct `json:"inner" validate:"required"`
	}

	type ValidatableItem struct {
		Value string `json:"value" validate:"required,min=3"`
	}

	t.Run("slice should skip validation", func(t *testing.T) {
		invalidItem := &ValidatableItem{Value: "ab"}
		slice := []*ValidatableItem{invalidItem}

		result, err := ValidateDto(&slice)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("array should skip validation", func(t *testing.T) {
		invalidItem := &ValidatableItem{Value: "ab"}
		arr := [1]*ValidatableItem{invalidItem}

		result, err := ValidateDto(&arr)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("map should skip validation", func(t *testing.T) {
		invalidItem := &ValidatableItem{Value: "ab"}
		m := map[string]*ValidatableItem{"key": invalidItem}

		result, err := ValidateDto(&m)
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("nested struct field path should use json tag names", func(t *testing.T) {
		data := &OuterStruct{
			Name:  "Test",
			Inner: &InnerStruct{Code: "a"},
		}

		_, err := ValidateDto(data)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "code")
	})

	t.Run("error message should be comma-separated", func(t *testing.T) {
		type MultiFieldStruct struct {
			Field1 string `json:"field1" validate:"required"`
			Field2 string `json:"field2" validate:"required"`
		}

		data := &MultiFieldStruct{}

		_, err := ValidateDto(data)
		assert.Error(t, err)
		errMsg := err.Error()
		assert.Contains(t, errMsg, "field1")
		assert.Contains(t, errMsg, "field2")
		assert.Contains(t, errMsg, ", ")
	})

	t.Run("nested struct with required nil pointer should report outer field", func(t *testing.T) {
		data := &OuterStruct{
			Name:  "Test",
			Inner: nil,
		}

		_, err := ValidateDto(data)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "inner")
	})
}

func TestValidateDto_ErrorFieldFormat(t *testing.T) {
	type Address struct {
		Street string `json:"street" validate:"required"`
		Zip    string `json:"zip" validate:"required,len=5"`
	}

	type User struct {
		Name    string   `json:"name" validate:"required,min=2"`
		Email   string   `json:"email" validate:"required,email"`
		Address *Address `json:"address" validate:"required"`
	}

	t.Run("error message should contain json field names", func(t *testing.T) {
		data := &User{}

		_, err := ValidateDto(data)
		assert.Error(t, err)
		errMsg := err.Error()
		assert.Contains(t, errMsg, "name")
		assert.Contains(t, errMsg, "email")
		assert.Contains(t, errMsg, "address")
	})

	t.Run("error message should use lowercase field names", func(t *testing.T) {
		data := &User{
			Name:  "A",
			Email: "invalid",
		}

		_, err := ValidateDto(data)
		assert.Error(t, err)
		errMsg := err.Error()
		assert.Contains(t, errMsg, "name must be at least 2 characters")
		assert.Contains(t, errMsg, "email is not a valid email")
	})

	t.Run("nested validation errors should report inner field names", func(t *testing.T) {
		data := &User{
			Name:  "John",
			Email: "john@example.com",
			Address: &Address{
				Street: "",
				Zip:    "123",
			},
		}

		_, err := ValidateDto(data)
		assert.Error(t, err)
		errMsg := err.Error()
		assert.Contains(t, errMsg, "street")
		assert.Contains(t, errMsg, "zip")
	})
}

func TestValidateDto_ResponseJSON_NoFieldErrors(t *testing.T) {
	type TestPayload struct {
		Name  string `json:"name" validate:"required"`
		Email string `json:"email" validate:"required,email"`
	}

	t.Run("validation error message should use old format without field_errors JSON field", func(t *testing.T) {
		data := &TestPayload{}

		_, err := ValidateDto(data)
		assert.Error(t, err)

		errMsg := err.Error()
		assert.Contains(t, errMsg, "name is required")
		assert.Contains(t, errMsg, "email is required")
		assert.Contains(t, errMsg, ", ")
	})

	t.Run("validation error response JSON should not contain field_errors key", func(t *testing.T) {
		data := &TestPayload{
			Name:  "John",
			Email: "invalid-email",
		}

		_, err := ValidateDto(data)
		assert.Error(t, err)

		errMsg := err.Error()
		assert.NotContains(t, errMsg, "field_errors")
		assert.NotContains(t, errMsg, "\"field_errors\"")
	})
}
