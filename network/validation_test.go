package network

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/afteracademy/goserve/v2/utility"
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
			Field: "t",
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
			Field: "t",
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
			Field: "a",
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
				City:    "",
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
			Address: nil,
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

func TestValidateDto_SingleStruct_FieldErrors(t *testing.T) {
	type TestDTO struct {
		Name  string `json:"name" validate:"required,min=3"`
		Age   int    `json:"age" validate:"gte=18"`
		Email string `json:"email" validate:"required,email"`
	}

	t.Run("should have exact field paths, rules, and messages for single DTO", func(t *testing.T) {
		dto := &TestDTO{
			Name:  "Jo",
			Age:   17,
			Email: "invalid",
		}

		_, err := ValidateDto(dto)
		assert.Error(t, err)

		var ve *utility.ValidationErrors
		assert.True(t, errors.As(err, &ve))
		assert.Len(t, ve.Errors, 3)

		expected := map[string]struct {
			Rule      string
			RuleParam string
			Message   string
		}{
			"name": {
				Rule:      "min",
				RuleParam: "3",
				Message:   "name must be at least 3 characters",
			},
			"age": {
				Rule:      "gte",
				RuleParam: "18",
				Message:   "age must be greater than or equal to 18",
			},
			"email": {
			Rule:      "email",
			RuleParam: "",
			Message:   "email is not a valid email",
		},
		}

		for _, fe := range ve.Errors {
			exp, ok := expected[fe.FieldPath]
			assert.True(t, ok, "unexpected field path: %s", fe.FieldPath)
			assert.Equal(t, exp.Rule, fe.Rule, "field: %s", fe.FieldPath)
			assert.Equal(t, exp.RuleParam, fe.RuleParam, "field: %s", fe.FieldPath)
			assert.Equal(t, exp.Message, fe.Message, "field: %s", fe.FieldPath)
			assert.Contains(t, err.Error(), fe.Message)
		}
	})
}

func TestValidateDto_NestedStruct_FieldErrors(t *testing.T) {
	type Address struct {
		City    string `json:"city" validate:"required"`
		Country string `json:"country" validate:"required,min=2"`
	}

	type User struct {
		Name    string   `json:"name" validate:"required,min=2"`
		Email   string   `json:"email" validate:"required,email"`
		Address *Address `json:"address" validate:"required"`
	}

	t.Run("should have exact field paths for nested DTO", func(t *testing.T) {
		user := &User{
			Name:  "J",
			Email: "invalid",
			Address: &Address{
				City:    "",
				Country: "U",
			},
		}

		_, err := ValidateDto(user)
		assert.Error(t, err)

		var ve *utility.ValidationErrors
		assert.True(t, errors.As(err, &ve))
		assert.Len(t, ve.Errors, 4)

		expected := map[string]struct {
			Rule      string
			RuleParam string
		}{
			"name": {
				Rule:      "min",
				RuleParam: "2",
			},
			"email": {
				Rule:      "email",
				RuleParam: "",
			},
			"address.city": {
				Rule:      "required",
				RuleParam: "",
			},
			"address.country": {
				Rule:      "min",
				RuleParam: "2",
			},
		}

		for _, fe := range ve.Errors {
			exp, ok := expected[fe.FieldPath]
			assert.True(t, ok, "unexpected field path: %s", fe.FieldPath)
			assert.Equal(t, exp.Rule, fe.Rule, "field: %s", fe.FieldPath)
			assert.Equal(t, exp.RuleParam, fe.RuleParam, "field: %s", fe.FieldPath)
			assert.NotEmpty(t, fe.Message)
		}
	})
}

func TestValidateDto_Batch_FieldErrors(t *testing.T) {
	type ItemDTO struct {
		Name  string `json:"name" validate:"required,min=3"`
		Price int    `json:"price" validate:"required,gte=0"`
	}

	t.Run("should have exact field paths for batch DTO", func(t *testing.T) {
		items := []ItemDTO{
			{Name: "Item 1", Price: 10},
			{Name: "I", Price: -5},
		}

		_, err := ValidateDto(&items)
		assert.Error(t, err)

		var ve *utility.ValidationErrors
		assert.True(t, errors.As(err, &ve))
		assert.Len(t, ve.Errors, 2)

		expected := map[string]struct {
			Rule      string
			RuleParam string
		}{
			"[1].name": {
				Rule:      "min",
				RuleParam: "3",
			},
			"[1].price": {
				Rule:      "gte",
				RuleParam: "0",
			},
		}

		for _, fe := range ve.Errors {
			exp, ok := expected[fe.FieldPath]
			assert.True(t, ok, "unexpected field path: %s", fe.FieldPath)
			assert.Equal(t, exp.Rule, fe.Rule, "field: %s", fe.FieldPath)
			assert.Equal(t, exp.RuleParam, fe.RuleParam, "field: %s", fe.FieldPath)
			assert.NotEmpty(t, fe.Message)
		}
	})

	t.Run("should validate empty slice without errors", func(t *testing.T) {
		var items []ItemDTO

		_, err := ValidateDto(&items)
		assert.NoError(t, err)
	})

	t.Run("should validate slice of pointers", func(t *testing.T) {
		items := []*ItemDTO{
			{Name: "Item 1", Price: 10},
			nil,
			{Name: "I", Price: -5},
		}

		_, err := ValidateDto(&items)
		assert.Error(t, err)

		var ve *utility.ValidationErrors
		assert.True(t, errors.As(err, &ve))
		assert.GreaterOrEqual(t, len(ve.Errors), 2)
	})
}

func TestValidateDto_Map_FieldErrors(t *testing.T) {
	type ItemDTO struct {
		Name  string `json:"name" validate:"required,min=3"`
		Price int    `json:"price" validate:"required,gte=0"`
	}

	t.Run("should have exact field paths for map value DTO", func(t *testing.T) {
		items := map[string]ItemDTO{
			"valid":   {Name: "Item 1", Price: 10},
			"invalid": {Name: "I", Price: -5},
		}

		_, err := ValidateDto(&items)
		assert.Error(t, err)

		var ve *utility.ValidationErrors
		assert.True(t, errors.As(err, &ve))
		assert.Len(t, ve.Errors, 2)

		expected := map[string]struct {
			Rule      string
			RuleParam string
		}{
			"[invalid].name": {
				Rule:      "min",
				RuleParam: "3",
			},
			"[invalid].price": {
				Rule:      "gte",
				RuleParam: "0",
			},
		}

		for _, fe := range ve.Errors {
			exp, ok := expected[fe.FieldPath]
			assert.True(t, ok, "unexpected field path: %s", fe.FieldPath)
			assert.Equal(t, exp.Rule, fe.Rule, "field: %s", fe.FieldPath)
			assert.Equal(t, exp.RuleParam, fe.RuleParam, "field: %s", fe.FieldPath)
			assert.NotEmpty(t, fe.Message)
		}
	})

	t.Run("should validate empty map without errors", func(t *testing.T) {
		var items map[string]ItemDTO

		_, err := ValidateDto(&items)
		assert.NoError(t, err)
	})

	t.Run("should validate map of pointers", func(t *testing.T) {
		items := map[string]*ItemDTO{
			"valid":   {Name: "Item 1", Price: 10},
			"nil":     nil,
			"invalid": {Name: "I", Price: -5},
		}

		_, err := ValidateDto(&items)
		assert.Error(t, err)
	})
}

func TestValidationErrors_BackwardCompatibility(t *testing.T) {
	t.Run("ValidationErrors.Error() should return comma-separated messages", func(t *testing.T) {
		fieldErrors := []utility.FieldError{
			{
				FieldPath: "Name",
				Rule:      "required",
				Message:   "name is required",
			},
			{
				FieldPath: "Age",
				Rule:      "gte",
				Message:   "age must be greater than or equal to 18",
			},
		}

		ve := utility.FieldErrorsToValidationErrors(fieldErrors)
		errMsg := ve.Error()

		assert.Contains(t, errMsg, "name is required")
		assert.Contains(t, errMsg, "age must be greater than or equal to 18")
		assert.Contains(t, errMsg, ", ")
	})

	t.Run("empty ValidationErrors should return base message", func(t *testing.T) {
		ve := utility.NewValidationErrors("validation failed", nil)
		assert.Equal(t, "validation failed", ve.Error())
	})

	t.Run("ValidationErrors should be marshalable to JSON", func(t *testing.T) {
		fieldErrors := []utility.FieldError{
			{
				FieldPath: "Name",
				Rule:      "required",
				Message:   "name is required",
			},
		}
		ve := utility.FieldErrorsToValidationErrors(fieldErrors)

		data, err := json.Marshal(ve)
		assert.NoError(t, err)

		var result map[string]any
		err = json.Unmarshal(data, &result)
		assert.NoError(t, err)

		assert.Contains(t, result, "message")
		assert.Contains(t, result, "errors")

		errorsArr, ok := result["errors"].([]any)
		assert.True(t, ok)
		assert.Len(t, errorsArr, 1)

		errorObj, ok := errorsArr[0].(map[string]any)
		assert.True(t, ok)
		assert.Equal(t, "Name", errorObj["field_path"])
		assert.Equal(t, "required", errorObj["rule"])
		assert.Equal(t, "name is required", errorObj["message"])
	})
}

func TestFieldError_ActualValueNotExposedInJSON(t *testing.T) {
	t.Run("FieldError should not serialize actual_value in JSON", func(t *testing.T) {
		fe := utility.FieldError{
			FieldPath:   "email",
			Rule:        "email",
			RuleParam:   "",
			Message:     "email is not a valid email",
			ActualValue: "user@secret.com",
			Location:    "body",
		}

		data, err := json.Marshal(fe)
		assert.NoError(t, err)

		var result map[string]any
		err = json.Unmarshal(data, &result)
		assert.NoError(t, err)

		assert.Contains(t, result, "field_path")
		assert.Contains(t, result, "rule")
		assert.Contains(t, result, "message")
		assert.Contains(t, result, "location")
		assert.NotContains(t, result, "actual_value")
	})

	t.Run("HTTP response should not expose actual_value", func(t *testing.T) {
		type SensitiveDTO struct {
			Email    string `json:"email" validate:"email"`
			Password string `json:"password" validate:"min=8"`
		}

		dto := &SensitiveDTO{
			Email:    "invalid-email",
			Password: "short",
		}

		_, err := ValidateDto(dto)
		assert.Error(t, err)

		var ve *utility.ValidationErrors
		assert.True(t, errors.As(err, &ve))
		assert.NotEmpty(t, ve.Errors)

		resp := NewBadRequestResponseWithFieldErrors(ve.Message, ve.Errors)

		data, err := json.Marshal(resp)
		assert.NoError(t, err)

		var result map[string]any
		err = json.Unmarshal(data, &result)
		assert.NoError(t, err)

		fieldErrors, ok := result["field_errors"].([]any)
		assert.True(t, ok)
		assert.NotEmpty(t, fieldErrors)

		for _, fe := range fieldErrors {
			feMap, ok := fe.(map[string]any)
			assert.True(t, ok)
			assert.NotContains(t, feMap, "actual_value")
			assert.Contains(t, feMap, "field_path")
			assert.Contains(t, feMap, "rule")
			assert.Contains(t, feMap, "message")
		}
	})

	t.Run("ValidationErrors internal should retain ActualValue", func(t *testing.T) {
		type TestDTO struct {
			Email string `json:"email" validate:"email"`
		}

		dto := &TestDTO{
			Email: "test@invalid",
		}

		_, err := ValidateDto(dto)
		assert.Error(t, err)

		var ve *utility.ValidationErrors
		assert.True(t, errors.As(err, &ve))
		assert.NotEmpty(t, ve.Errors)

		for _, fe := range ve.Errors {
			assert.Equal(t, "test@invalid", fe.ActualValue)
			assert.NotEmpty(t, fe.FieldPath)
			assert.NotEmpty(t, fe.Rule)
		}
	})
}
