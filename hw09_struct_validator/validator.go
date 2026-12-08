package hw09structvalidator

import (
	"fmt"
	"reflect"
	"strings"
)

type ValidationError struct {
	Field string
	Err   error
}

type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	messages := make([]string, len(v))
	for i, violation := range v {
		messages[i] = fmt.Sprintf("%s: %v", violation.Field, violation.Err)
	}
	return strings.Join(messages, "; ")
}

func (v ValidationErrors) Unwrap() []error {
	causes := make([]error, 0, len(v))
	for _, violation := range v {
		if violation.Err != nil {
			causes = append(causes, violation.Err)
		}
	}
	return causes
}

func Validate(v interface{}) error {
	value := reflect.ValueOf(v)
	if value.Kind() != reflect.Struct {
		return fmt.Errorf("validate expects a struct, got %T", v)
	}

	var violations ValidationErrors
	for i := range value.NumField() {
		field := value.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		tag, ok := field.Tag.Lookup("validate")
		if !ok {
			continue
		}
		var err error
		violations, err = validateField(violations, field.Name, tag, value.Field(i))
		if err != nil {
			return fmt.Errorf("%s: %w", field.Name, err)
		}
	}
	if len(violations) == 0 {
		return nil
	}
	return violations
}

func validateField(violations ValidationErrors, name, tag string, value reflect.Value) (ValidationErrors, error) {
	kind := value.Kind()
	isSlice := kind == reflect.Slice
	if isSlice {
		kind = value.Type().Elem().Kind()
	}
	if kind != reflect.String && kind != reflect.Int {
		return nil, fmt.Errorf("unsupported field type %s", value.Type())
	}
	rules, err := compileRules(tag, kind)
	if err != nil {
		return nil, err
	}
	if !isSlice {
		return applyRules(violations, name, value, rules), nil
	}
	for i := range value.Len() {
		violations = applyRules(violations, name, value.Index(i), rules)
	}
	return violations, nil
}

func applyRules(violations ValidationErrors, name string, value reflect.Value, rules []valueRule) ValidationErrors {
	for _, rule := range rules {
		if err := rule(value); err != nil {
			violations = append(violations, ValidationError{Field: name, Err: err})
		}
	}
	return violations
}
