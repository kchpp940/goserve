package network

import (
	"errors"
	"reflect"
	"strconv"

	"github.com/afteracademy/goserve/v2/utility"
	"github.com/go-playground/validator/v10"
)

func ValidateDto[T any](payload *T) (*T, error) {
	rv := reflect.ValueOf(payload)
	if !rv.IsValid() ||
		rv.Kind() != reflect.Pointer ||
		rv.IsNil() {
		return payload, errors.New("invalid payload for validation")
	}

	elem := rv.Elem()

	if elem.Kind() == reflect.Slice ||
		elem.Kind() == reflect.Array {
		return validateSliceOrArray(payload, elem)
	}

	if elem.Kind() == reflect.Map {
		return validateMap(payload, elem)
	}

	if elem.Kind() != reflect.Struct {
		return payload, errors.New("only struct payloads are valid for validation")
	}

	return validateSingleStruct(payload, elem)
}

func validateSingleStruct[T any](payload *T, val reflect.Value) (*T, error) {
	v := validator.New()
	v.RegisterTagNameFunc(CustomTagNameFunc())

	if err := v.Struct(val.Addr().Interface()); err != nil {
		fieldErrors := utility.ToFieldErrors(err, payload)
		return payload, utility.FieldErrorsToValidationErrors(fieldErrors)
	}

	if dto, ok := any(payload).(Dto[T]); ok {
		return dto.GetValue(), nil
	}

	return payload, nil
}

func validateSliceOrArray[T any](payload *T, val reflect.Value) (*T, error) {
	if val.Len() == 0 {
		return payload, nil
	}

	var allFieldErrors []utility.FieldError
	v := validator.New()
	v.RegisterTagNameFunc(CustomTagNameFunc())

	for i := 0; i < val.Len(); i++ {
		elem := val.Index(i)
		elemKind := elem.Kind()

		if elemKind == reflect.Pointer || elemKind == reflect.Interface {
			if elem.IsNil() {
				continue
			}
			elem = elem.Elem()
			elemKind = elem.Kind()
		}

		if elemKind != reflect.Struct {
			continue
		}

		if err := v.Struct(elem.Addr().Interface()); err != nil {
			fieldErrors := utility.ToFieldErrors(err, elem.Addr().Interface())
			for _, fe := range fieldErrors {
				fe.FieldPath = formatIndexPath(i, fe.FieldPath)
				allFieldErrors = append(allFieldErrors, fe)
			}
		}
	}

	if len(allFieldErrors) > 0 {
		return payload, utility.FieldErrorsToValidationErrors(allFieldErrors)
	}

	return payload, nil
}

func validateMap[T any](payload *T, val reflect.Value) (*T, error) {
	if val.Len() == 0 {
		return payload, nil
	}

	var allFieldErrors []utility.FieldError
	v := validator.New()
	v.RegisterTagNameFunc(CustomTagNameFunc())

	for _, key := range val.MapKeys() {
		elem := val.MapIndex(key)
		elemKind := elem.Kind()

		var elemValue reflect.Value
		if elemKind == reflect.Pointer || elemKind == reflect.Interface {
			if elem.IsNil() {
				continue
			}
			elemValue = elem.Elem()
			elemKind = elemValue.Kind()
		} else {
			elemValue = elem
		}

		if elemKind != reflect.Struct {
			continue
		}

		elemInterface := elemValue.Interface()
		if err := v.Struct(elemInterface); err != nil {
			fieldErrors := utility.ToFieldErrors(err, elemInterface)
			keyStr := formatMapKey(key)
			for _, fe := range fieldErrors {
				fe.FieldPath = formatMapPath(keyStr, fe.FieldPath)
				allFieldErrors = append(allFieldErrors, fe)
			}
		}
	}

	if len(allFieldErrors) > 0 {
		return payload, utility.FieldErrorsToValidationErrors(allFieldErrors)
	}

	return payload, nil
}

func formatIndexPath(index int, fieldPath string) string {
	indexStr := strconv.Itoa(index)
	if fieldPath == "" {
		return "[" + indexStr + "]"
	}
	return "[" + indexStr + "]." + fieldPath
}

func formatMapKey(key reflect.Value) string {
	switch key.Kind() {
	case reflect.String:
		return key.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(key.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(key.Uint(), 10)
	default:
		return "key"
	}
}

func formatMapPath(key string, fieldPath string) string {
	if fieldPath == "" {
		return "[" + key + "]"
	}
	return "[" + key + "]." + fieldPath
}

func processErrors[T any](payload *T, err error) error {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		fieldErrors := utility.ToFieldErrors(validationErrors, payload)
		return utility.FieldErrorsToValidationErrors(fieldErrors)
	}

	if _, ok := err.(*utility.ValidationErrors); ok {
		return err
	}

	fieldErrors := utility.ToFieldErrors(err, payload)
	if len(fieldErrors) > 0 && (fieldErrors[0].Rule != "unknown" || err == nil) {
		return utility.FieldErrorsToValidationErrors(fieldErrors)
	}

	return err
}
