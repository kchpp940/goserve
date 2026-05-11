package network

import (
	"errors"
	"reflect"
	"strings"

	"github.com/afteracademy/goserve/v2/utility"
	"github.com/go-playground/validator/v10"
)

type validationContext struct {
	validator *validator.Validate
}

func newValidationContext() *validationContext {
	v := validator.New()
	v.RegisterTagNameFunc(CustomTagNameFunc())
	return &validationContext{
		validator: v,
	}
}

type validatorStrategy interface {
	Supports(rv reflect.Value) bool
	Validate(rv reflect.Value, payload any, ctx *validationContext) error
}

type errorFormatStrategy interface {
	Supports(payload any) bool
	Format(err validator.ValidationErrors, payload any) ([]string, error)
}



type structStrategy struct{}

func newStructStrategy() *structStrategy {
	return &structStrategy{}
}

func (s *structStrategy) Supports(rv reflect.Value) bool {
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return false
	}
	return rv.Elem().Kind() == reflect.Struct
}

func (s *structStrategy) Validate(rv reflect.Value, payload any, ctx *validationContext) error {
	return ctx.validator.Struct(payload)
}

type collectionStrategy struct{}

func newCollectionStrategy() *collectionStrategy {
	return &collectionStrategy{}
}

func (s *collectionStrategy) Supports(rv reflect.Value) bool {
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return false
	}
	elemKind := rv.Elem().Kind()
	return elemKind == reflect.Slice || elemKind == reflect.Map || elemKind == reflect.Array
}

func (s *collectionStrategy) Validate(rv reflect.Value, payload any, ctx *validationContext) error {
	return nil
}

type dtoResultExtractor struct{}

func newDtoResultExtractor() *dtoResultExtractor {
	return &dtoResultExtractor{}
}

func extractDtoResult[T any](extractor *dtoResultExtractor, payload *T) (*T, error) {
	if dto, ok := any(payload).(Dto[T]); ok {
		return dto.GetValue(), nil
	}
	return payload, nil
}

type dtoVErrorFormatStrategy struct{}

func newDtoVErrorFormatStrategy() *dtoVErrorFormatStrategy {
	return &dtoVErrorFormatStrategy{}
}

func (s *dtoVErrorFormatStrategy) Supports(payload any) bool {
	_, ok := payload.(interface {
		ValidateErrors(errs validator.ValidationErrors) ([]string, error)
	})
	return ok
}

func (s *dtoVErrorFormatStrategy) Format(err validator.ValidationErrors, payload any) ([]string, error) {
	if d, ok := payload.(interface {
		ValidateErrors(errs validator.ValidationErrors) ([]string, error)
	}); ok {
		return d.ValidateErrors(err)
	}
	return nil, errors.New("payload does not implement ValidateErrors")
}

type defaultErrorFormatStrategy struct{}

func newDefaultErrorFormatStrategy() *defaultErrorFormatStrategy {
	return &defaultErrorFormatStrategy{}
}

func (s *defaultErrorFormatStrategy) Supports(payload any) bool {
	return true
}

func (s *defaultErrorFormatStrategy) Format(err validator.ValidationErrors, payload any) ([]string, error) {
	return utility.FormatValidationErrors(err), nil
}

type errorFormatter struct {
	strategies []errorFormatStrategy
}

func newErrorFormatter() *errorFormatter {
	return &errorFormatter{
		strategies: []errorFormatStrategy{
			newDtoVErrorFormatStrategy(),
			newDefaultErrorFormatStrategy(),
		},
	}
}

func (f *errorFormatter) Format(payload any, err error) error {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, strat := range f.strategies {
			if strat.Supports(payload) {
				msgs, e := strat.Format(validationErrors, payload)
				if e != nil {
					return e
				}
				return f.joinErrors(msgs)
			}
		}
	}
	return err
}

func (f *errorFormatter) joinErrors(msgs []string) error {
	if len(msgs) == 0 {
		return nil
	}
	var msg strings.Builder
	br := ", "
	for _, m := range msgs {
		msg.WriteString(m + br)
	}
	errorMsg := msg.String()
	if len(errorMsg) > 0 {
		errorMsg = errorMsg[:len(errorMsg)-len(br)]
	}
	return errors.New(errorMsg)
}

func ValidateDto[T any](payload *T) (*T, error) {
	rv := reflect.ValueOf(payload)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer || rv.IsNil() {
		return payload, errors.New("invalid payload for validation")
	}

	collectionStrat := newCollectionStrategy()
	if collectionStrat.Supports(rv) {
		return payload, nil
	}

	structStrat := newStructStrategy()
	if !structStrat.Supports(rv) {
		return payload, errors.New("only struct payloads are valid for validation")
	}

	ctx := newValidationContext()

	if err := structStrat.Validate(rv, payload, ctx); err != nil {
		formatter := newErrorFormatter()
		e := formatter.Format(payload, err)
		return payload, e
	}

	extractor := newDtoResultExtractor()
	return extractDtoResult(extractor, payload)
}

func processErrors[T any](payload *T, err error) error {
	formatter := newErrorFormatter()
	return formatter.Format(payload, err)
}
