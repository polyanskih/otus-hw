package hw09structvalidator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	ErrInvalidLength   = errors.New("invalid length")
	ErrRegexpMismatch  = errors.New("regular expression does not match")
	ErrValueNotAllowed = errors.New("value is not in the allowed set")
	ErrBelowMin        = errors.New("value is below the minimum")
	ErrAboveMax        = errors.New("value is above the maximum")
)

type valueRule func(reflect.Value) error

func compileRules(tag string, kind reflect.Kind) ([]valueRule, error) {
	var rules []valueRule
	for {
		name, argument, ok := strings.Cut(tag, ":")
		if !ok || name == "" || strings.ContainsRune(name, '|') {
			return nil, fmt.Errorf("invalid validate rule %q", tag)
		}
		end := strings.IndexByte(argument, '|')
		if name == "regexp" && end >= 0 {
			end = regexpArgumentEnd(argument)
		}
		if end < 0 {
			end = len(argument)
		}
		if end == 0 {
			return nil, fmt.Errorf("missing argument for %q", name)
		}
		rule, err := compileRule(kind, name, argument[:end])
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", name, err)
		}
		rules = append(rules, rule)
		if end == len(argument) {
			return rules, nil
		}
		tag = argument[end+1:]
	}
}

func compileRule(kind reflect.Kind, name, argument string) (valueRule, error) {
	if kind == reflect.String {
		switch name {
		case "len":
			return lengthRule(argument)
		case "regexp":
			return matchRule(argument)
		case "in":
			allowed := strings.Split(argument, ",")
			return func(v reflect.Value) error {
				if !slices.Contains(allowed, v.String()) {
					return fmt.Errorf("%w: %q", ErrValueNotAllowed, v.String())
				}
				return nil
			}, nil
		}
	} else {
		switch name {
		case "min", "max":
			return boundRule(name, argument)
		case "in":
			return intInRule(argument)
		}
	}
	return nil, fmt.Errorf("unsupported for %s", kind)
}

func lengthRule(argument string) (valueRule, error) {
	expected, err := strconv.Atoi(argument)
	if err != nil {
		return nil, err
	}
	if expected < 0 {
		return nil, fmt.Errorf("negative length %d", expected)
	}
	return func(v reflect.Value) error {
		if count := utf8.RuneCountInString(v.String()); count != expected {
			return fmt.Errorf("%w: got %d, want %d", ErrInvalidLength, count, expected)
		}
		return nil
	}, nil
}

func matchRule(argument string) (valueRule, error) {
	pattern, err := regexp.Compile(argument)
	if err != nil {
		return nil, err
	}
	return func(v reflect.Value) error {
		if !pattern.MatchString(v.String()) {
			return fmt.Errorf("%w: pattern %q", ErrRegexpMismatch, argument)
		}
		return nil
	}, nil
}

func boundRule(name, argument string) (valueRule, error) {
	bound, err := strconv.Atoi(argument)
	if err != nil {
		return nil, err
	}
	return func(v reflect.Value) error {
		number := v.Int()
		switch {
		case name == "min" && number < int64(bound):
			return fmt.Errorf("%w: %d < %d", ErrBelowMin, number, bound)
		case name == "max" && number > int64(bound):
			return fmt.Errorf("%w: %d > %d", ErrAboveMax, number, bound)
		}
		return nil
	}, nil
}

func intInRule(argument string) (valueRule, error) {
	parts := strings.Split(argument, ",")
	allowed := make([]int64, len(parts))
	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil {
			return nil, err
		}
		allowed[i] = int64(number)
	}
	return func(v reflect.Value) error {
		if !slices.Contains(allowed, v.Int()) {
			return fmt.Errorf("%w: %d", ErrValueNotAllowed, v.Int())
		}
		return nil
	}, nil
}

var rulePrefix = regexp.MustCompile(`^[[:alpha:]_][[:alnum:]_-]*:`)

func regexpArgumentEnd(pattern string) int {
	depth := 0
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '\\':
			i++
			if i < len(pattern) && pattern[i] == 'Q' {
				end := strings.Index(pattern[i+1:], `\E`)
				if end < 0 {
					return len(pattern)
				}
				i += end + 2
			}
		case '[':
			i = regexpClassEnd(pattern, i+1)
		case '(':
			depth++
		case ')':
			depth--
		case '|':
			if depth == 0 && (i+1 == len(pattern) || rulePrefix.MatchString(pattern[i+1:])) {
				return i
			}
		}
	}
	return len(pattern)
}

func regexpClassEnd(pattern string, start int) int {
	if start < len(pattern) && pattern[start] == '^' {
		start++
	}
	if start < len(pattern) && pattern[start] == ']' {
		start++
	}
	for i := start; i < len(pattern); i++ {
		switch pattern[i] {
		case '\\':
			i++
		case '[':
			if strings.HasPrefix(pattern[i:], "[:") {
				if end := strings.Index(pattern[i+2:], ":]"); end >= 0 {
					i += end + 3
				}
			}
		case ']':
			return i
		}
	}
	return len(pattern)
}
