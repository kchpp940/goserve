package utility

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

type FieldError struct {
	FieldPath   string      `json:"field_path"`
	Rule        string      `json:"rule"`
	RuleParam   string      `json:"rule_param,omitempty"`
	Message     string      `json:"message"`
	ActualValue any         `json:"-"`
	Location    string      `json:"location,omitempty"`
}

type ValidationErrors struct {
	Message string       `json:"message"`
	Errors  []FieldError `json:"errors,omitempty"`
}

func (e *ValidationErrors) Error() string {
	if len(e.Errors) == 0 {
		return e.Message
	}

	msgs := make([]string, 0, len(e.Errors))
	for _, fe := range e.Errors {
		msgs = append(msgs, fe.Message)
	}

	return strings.Join(msgs, ", ")
}

func (e *ValidationErrors) JSON() ([]byte, error) {
	return json.Marshal(e)
}

func NewValidationErrors(message string, errs []FieldError) *ValidationErrors {
	if message == "" {
		message = "validation failed"
	}
	return &ValidationErrors{
		Message: message,
		Errors:  errs,
	}
}

func FieldErrorsToValidationErrors(fieldErrors []FieldError) *ValidationErrors {
	msgs := make([]string, 0, len(fieldErrors))
	for _, fe := range fieldErrors {
		msgs = append(msgs, fe.Message)
	}

	message := strings.Join(msgs, ", ")
	if message == "" {
		message = "validation failed"
	}

	return &ValidationErrors{
		Message: message,
		Errors:  fieldErrors,
	}
}

func getMessage(tag, field, param string) string {
	format, ok := Messages[tag]
	if !ok {
		format = "%s is invalid"
	}

	verbCount := strings.Count(format, "%s")

	switch verbCount {
	case 1:
		return fmt.Sprintf(format, field)
	case 2:
		return fmt.Sprintf(format, field, param)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

func ToFieldErrors(err error, payload any) []FieldError {
	var errs validator.ValidationErrors
	if !errors.As(err, &errs) {
		return []FieldError{
			{
				FieldPath: "",
				Rule:      "unknown",
				Message:   "invalid request",
			},
		}
	}

	payloadVal := reflect.Value{}
	if payload != nil {
		rv := reflect.ValueOf(payload)
		if rv.IsValid() && rv.Kind() == reflect.Pointer && !rv.IsNil() {
			payloadVal = rv.Elem()
		}
	}

	result := make([]FieldError, 0, len(errs))
	for _, e := range errs {
		fieldPath := e.Namespace()

		if idx := strings.Index(fieldPath, "."); idx != -1 {
			fieldPath = fieldPath[idx+1:]
		}

		fieldName := strings.ToLower(e.Field())
		rule := e.Tag()
		param := e.Param()
		message := getMessage(rule, fieldName, param)

		var actualValue any
		var location string
		if payloadVal.IsValid() {
			fieldPathParts := strings.Split(e.StructNamespace(), ".")
			if len(fieldPathParts) > 1 {
				actualValue, location = getFieldValueAndLocation(payloadVal, fieldPathParts[1:])
			}
		}

		result = append(result, FieldError{
			FieldPath:   fieldPath,
			Rule:        rule,
			RuleParam:   param,
			Message:     message,
			ActualValue: actualValue,
			Location:    location,
		})
	}

	return result
}

func getFieldValueAndLocation(val reflect.Value, pathParts []string) (any, string) {
	if !val.IsValid() || len(pathParts) == 0 {
		return nil, ""
	}

	current := val
	var location string

	for i, part := range pathParts {
		isLast := i == len(pathParts)-1

		switch current.Kind() {
		case reflect.Pointer:
			if current.IsNil() {
				return nil, location
			}
			current = current.Elem()
		case reflect.Interface:
			if current.IsNil() {
				return nil, location
			}
			current = current.Elem()
		}

		if current.Kind() == reflect.Struct {
			field := current.FieldByName(part)
			if !field.IsValid() {
				return nil, location
			}

			if isLast {
				if field.CanInterface() {
					return field.Interface(), location
				}
				return nil, location
			}

			current = field
		}
	}

	return nil, location
}

func FormatValidationErrorsAsFieldErrors(err error, payload any) []FieldError {
	return ToFieldErrors(err, payload)
}
