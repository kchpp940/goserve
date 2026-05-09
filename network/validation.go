package network

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/afteracademy/goserve/v2/utility"
	"github.com/go-playground/validator/v10"
)

// payload should be a pointer to struct
func ValidateDto[T any](payload *T) (*T, error) {
	// do not validate nil or non-struct pointers
	rv := reflect.ValueOf(payload)
	if !rv.IsValid() ||
		rv.Kind() != reflect.Pointer ||
		rv.IsNil() {
		return payload, errors.New("invalid payload for validation")
	}

	elem := rv.Elem()
	switch elem.Kind() {
	case reflect.Slice, reflect.Array:
		return validateSliceOrArray(payload, elem)
	case reflect.Map:
		return validateMap(payload, elem)
	case reflect.Struct:
		return validateStruct(payload)
	default:
		return payload, errors.New("only struct payloads are valid for validation")
	}
}

func validateSliceOrArray[T any](payload *T, elem reflect.Value) (*T, error) {
	if elem.Len() == 0 {
		return payload, nil
	}

	elemType := elem.Type().Elem()
	isPointerElem := elemType.Kind() == reflect.Pointer
	var structType reflect.Type

	if isPointerElem {
		if elemType.Elem().Kind() != reflect.Struct {
			return payload, nil
		}
		structType = elemType.Elem()
	} else {
		if elemType.Kind() != reflect.Struct {
			return payload, nil
		}
		structType = elemType
	}

	_ = structType

	v := validator.New()
	v.RegisterTagNameFunc(CustomTagNameFunc())

	var allErrors []string

	for i := 0; i < elem.Len(); i++ {
		item := elem.Index(i)
		positionPrefix := fmt.Sprintf("[%d]", i)

		validationResult := validateCollectionElement(v, item, isPointerElem, positionPrefix)
		allErrors = append(allErrors, validationResult...)
	}

	if len(allErrors) > 0 {
		var msg strings.Builder
		br := ", "
		for _, m := range allErrors {
			msg.WriteString(m + br)
		}
		errorMsg := msg.String()
		if len(errorMsg) > 0 {
			errorMsg = errorMsg[:len(errorMsg)-len(br)]
		}
		return payload, errors.New(errorMsg)
	}

	return payload, nil
}

func validateCollectionElement(
	v *validator.Validate,
	item reflect.Value,
	isPointerElem bool,
	positionPrefix string,
) []string {
	var errors []string

	var itemToValidate reflect.Value
	if isPointerElem {
		if item.IsNil() {
			errors = append(errors, fmt.Sprintf("%s: element is nil", positionPrefix))
			return errors
		}
		itemToValidate = item
	} else {
		var addr reflect.Value
		if item.CanAddr() {
			addr = item.Addr()
		} else {
			itemCopy := reflect.New(item.Type())
			itemCopy.Elem().Set(item)
			addr = itemCopy
		}
		itemToValidate = addr
	}

	itemInterface := itemToValidate.Interface()

	validateErrors, hasDtoV, customErrorMsgs := checkAndValidateDto(v, itemInterface)
	if validateErrors != nil {
		for _, ve := range validateErrors {
			errors = append(errors, formatValidationErrorWithPrefix(positionPrefix, ve))
		}
	} else if hasDtoV {
		for _, msg := range customErrorMsgs {
			errors = append(errors, fmt.Sprintf("%s: %s", positionPrefix, msg))
		}
	}

	return errors
}

func checkAndValidateDto(
	v *validator.Validate,
	itemInterface interface{},
) (validator.ValidationErrors, bool, []string) {
	itemValue := reflect.ValueOf(itemInterface)

	getValueMethod := itemValue.MethodByName("GetValue")
	if getValueMethod.IsValid() {
		results := getValueMethod.Call(nil)
		if len(results) > 0 && !results[0].IsNil() {
			unwrappedValue := results[0].Interface()

			validateErrorsMethod := itemValue.MethodByName("ValidateErrors")
			if validateErrorsMethod.IsValid() {
				err := v.Struct(unwrappedValue)
				if err != nil {
					if validationErrors, ok := err.(validator.ValidationErrors); ok {
						validateResults := validateErrorsMethod.Call([]reflect.Value{
							reflect.ValueOf(validationErrors),
						})
						if len(validateResults) == 2 {
							if !validateResults[1].IsNil() {
								return nil, true, []string{validateResults[1].Interface().(error).Error()}
							}
							return nil, true, validateResults[0].Interface().([]string)
						}
					}
					return nil, true, []string{err.Error()}
				}
				return nil, true, nil
			}

			err := v.Struct(unwrappedValue)
			if err != nil {
				if validationErrors, ok := err.(validator.ValidationErrors); ok {
					return validationErrors, false, nil
				}
				return nil, false, []string{err.Error()}
			}
			return nil, false, nil
		}
	}

	err := v.Struct(itemInterface)
	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			return validationErrors, false, nil
		}
		return nil, false, []string{err.Error()}
	}

	return nil, false, nil
}

func validateMap[T any](payload *T, elem reflect.Value) (*T, error) {
	if elem.Len() == 0 {
		return payload, nil
	}

	elemType := elem.Type().Elem()
	isPointerElem := elemType.Kind() == reflect.Pointer
	var structType reflect.Type

	if isPointerElem {
		if elemType.Elem().Kind() != reflect.Struct {
			return payload, nil
		}
		structType = elemType.Elem()
	} else {
		if elemType.Kind() != reflect.Struct {
			return payload, nil
		}
		structType = elemType
	}

	_ = structType

	v := validator.New()
	v.RegisterTagNameFunc(CustomTagNameFunc())

	keys := elem.MapKeys()
	sortedKeys := make([]string, 0, len(keys))
	keyMap := make(map[string]reflect.Value)

	for _, key := range keys {
		keyStr := fmt.Sprintf("%v", key.Interface())
		sortedKeys = append(sortedKeys, keyStr)
		keyMap[keyStr] = key
	}

	sort.Strings(sortedKeys)

	var allErrors []string

	for _, keyStr := range sortedKeys {
		key := keyMap[keyStr]
		value := elem.MapIndex(key)
		positionPrefix := fmt.Sprintf("[\"%s\"]", keyStr)

		validationResult := validateCollectionElement(v, value, isPointerElem, positionPrefix)
		allErrors = append(allErrors, validationResult...)
	}

	if len(allErrors) > 0 {
		var msg strings.Builder
		br := ", "
		for _, m := range allErrors {
			msg.WriteString(m + br)
		}
		errorMsg := msg.String()
		if len(errorMsg) > 0 {
			errorMsg = errorMsg[:len(errorMsg)-len(br)]
		}
		return payload, errors.New(errorMsg)
	}

	return payload, nil
}

func formatValidationErrorWithPrefix(prefix string, ve validator.FieldError) string {
	format, ok := utility.Messages[ve.Tag()]
	if !ok {
		format = "%s is invalid"
	}

	namespace := ve.Namespace()
	fieldPath := namespace
	if idx := strings.Index(namespace, "."); idx != -1 {
		fieldPath = namespace[idx+1:]
	}

	param := ve.Param()
	var positionedField string
	if fieldPath == "" {
		positionedField = prefix
	} else {
		positionedField = fmt.Sprintf("%s.%s", prefix, fieldPath)
	}

	verbCount := strings.Count(format, "%s")

	switch verbCount {
	case 1:
		return fmt.Sprintf(format, positionedField)
	case 2:
		return fmt.Sprintf(format, positionedField, param)
	default:
		return fmt.Sprintf("%s is invalid", positionedField)
	}
}

func validateStruct[T any](payload *T) (*T, error) {
	v := validator.New()
	v.RegisterTagNameFunc(CustomTagNameFunc())
	if err := v.Struct(payload); err != nil {
		e := processErrors(payload, err)
		return payload, e
	}

	if dto, ok := any(payload).(Dto[T]); ok {
		return dto.GetValue(), nil
	}

	return payload, nil
}

// payload should be a pointer to struct
func processErrors[T any](payload *T, err error) error {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		var msgs []string
		if d, ok := any(payload).(DtoV[T]); ok {
			vmsgs, e := d.ValidateErrors(validationErrors)
			if e != nil {
				return e
			}
			msgs = vmsgs
		} else {
			msgs = utility.FormatValidationErrors(err)
		}

		var msg strings.Builder
		br := ", "
		for _, m := range msgs {
			msg.WriteString(m + br)
		}
		// Remove the trailing separator
		errorMsg := msg.String()
		if len(errorMsg) > 0 {
			errorMsg = errorMsg[:len(errorMsg)-len(br)]
		}
		return errors.New(errorMsg)
	}
	return err
}
