package hw09structvalidator

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type UserRole string

// Test the function on different structures and other types.
type (
	User struct {
		ID     string `json:"id" validate:"len:36"`
		Name   string
		Age    int             `validate:"min:18|max:50"`
		Email  string          `validate:"regexp:^\\w+@\\w+\\.\\w+$"`
		Role   UserRole        `validate:"in:admin,stuff"`
		Phones []string        `validate:"len:11"`
		meta   json.RawMessage //nolint:unused
	}

	App struct {
		Version string `validate:"len:5"`
	}

	Token struct {
		Header    []byte
		Payload   []byte
		Signature []byte
	}

	Response struct {
		Code int    `validate:"in:200,404,500"`
		Body string `json:"omitempty"`
	}
)

func TestValidateValidStructs(t *testing.T) {
	type rank int

	tests := []struct {
		name  string
		input any
	}{
		{
			name: "template user with named string",
			input: User{
				ID:     strings.Repeat("x", 36),
				Age:    18,
				Email:  "alice@example.org",
				Role:   "admin",
				Phones: []string{"12345678901", "00123456789"},
			},
		},
		{
			name: "Unicode length, inclusive bounds and named slice elements",
			input: struct {
				Name  string `validate:"len:2"`
				Ranks []rank `validate:"min:-2|max:2|in:-2,0,2"`
			}{Name: "Ж🙂", Ranks: []rank{-2, 0, 2}},
		},
		{
			name: "zero length, nil slices and ignored fields",
			input: struct {
				Empty  string   `validate:"len:0"`
				Nums   []int    `validate:"min:1"`
				Words  []string `validate:"regexp:^x$"`
				Opaque []byte
				Other  bool `json:"other"`
				hidden int  `validate:"unrecognized"`
			}{hidden: -1},
		},
		{name: "template application", input: App{Version: "1.2.3"}},
		{name: "template response", input: Response{Code: 404}},
		{name: "template token", input: Token{Header: []byte{1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Validate(tt.input); err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestValidateRegexWithPipes(t *testing.T) {
	input := struct {
		Group   string `validate:"regexp:^(red|blue)$|len:4"`
		Literal string `validate:"regexp:^left\\|right$|len:10"`
		Class   string `validate:"regexp:^[[:alpha:]|]+$|len:3"`
		Quoted  string `validate:"regexp:^\\Qx|len:y\\E$|len:7"`
		Bare    string `validate:"regexp:^red$|^blue$|len:4"`
	}{Group: "blue", Literal: "left|right", Class: "A|Z", Quoted: "x|len:y", Bare: "blue"}

	if err := Validate(input); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	input.Group = "red"
	err := Validate(input)
	var violations ValidationErrors
	if !errors.As(err, &violations) || len(violations) != 1 || violations[0].Field != "Group" ||
		!errors.Is(violations[0].Err, ErrInvalidLength) {
		t.Fatalf("Validate() = %v, want the Group length violation", err)
	}
}

func TestValidateAggregatesFieldElementAndRuleFailures(t *testing.T) {
	input := struct {
		Title string     `json:"title" validate:"len:3|regexp:^\\d+$"`
		Codes []int      `validate:"min:-1|max:1|in:-1,0,1"`
		Roles []UserRole `validate:"in:admin,staff"`
	}{
		Title: "X",
		Codes: []int{-2, 0, 2, -2},
		Roles: []UserRole{"visitor", "admin", "guest"},
	}
	want := []ValidationError{
		{Field: "Title", Err: ErrInvalidLength},
		{Field: "Title", Err: ErrRegexpMismatch},
		{Field: "Codes", Err: ErrBelowMin},
		{Field: "Codes", Err: ErrValueNotAllowed},
		{Field: "Codes", Err: ErrAboveMax},
		{Field: "Codes", Err: ErrValueNotAllowed},
		{Field: "Codes", Err: ErrBelowMin},
		{Field: "Codes", Err: ErrValueNotAllowed},
		{Field: "Roles", Err: ErrValueNotAllowed},
		{Field: "Roles", Err: ErrValueNotAllowed},
	}

	err := Validate(input)
	var got ValidationErrors
	if !errors.As(err, &got) {
		t.Fatalf("Validate() = %v, want ValidationErrors", err)
	}
	if message := err.Error(); message == "" {
		t.Error("ValidationErrors.Error() is empty")
	}
	if len(got) != len(want) {
		t.Fatalf("got %d violations, want %d: %v", len(got), len(want), err)
	}
	for i, violation := range got {
		if violation.Field != want[i].Field || !errors.Is(violation.Err, want[i].Err) {
			t.Errorf("violation %d = {%q, %v}, want {%q, %v}", i, violation.Field, violation.Err, want[i].Field, want[i].Err)
		}
		if errors.Unwrap(violation.Err) == nil {
			t.Errorf("violation %d does not wrap its cause", i)
		}
	}
}

func TestValidateProgramErrors(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{name: "nil", input: nil},
		{name: "pointer", input: &User{}},
		{name: "scalar", input: "User"},
		{name: "slice", input: []User{}},
		{
			name: "empty validate tag",
			input: struct {
				Value string `validate:""`
			}{},
		},
		{
			name: "missing rule argument separator",
			input: struct {
				Value string `validate:"len"`
			}{},
		},
		{
			name: "unknown rule",
			input: struct {
				Value string `validate:"unsupported:1"`
			}{},
		},
		{
			name: "wrong rule for type",
			input: struct {
				Value string `validate:"min:1"`
			}{},
		},
		{
			name: "unsupported tagged type",
			input: struct {
				Value []bool `validate:"in:true"`
			}{},
		},
		{
			name: "negative string length",
			input: struct {
				Value string `validate:"len:-1"`
			}{},
		},
		{
			name: "invalid regexp on an empty slice",
			input: struct {
				Value []string `validate:"regexp:["`
			}{},
		},
		{
			name: "invalid number after matching an allowed value",
			input: struct {
				Value int `validate:"in:0,broken"`
			}{},
		},
		{
			name: "program error after a field validation error",
			input: struct {
				Name string `validate:"len:1"`
				Age  int    `validate:"min:broken"`
			}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.input)
			if err == nil {
				t.Fatal("Validate() = nil, want a program error")
			}
			var violations ValidationErrors
			if errors.As(err, &violations) {
				t.Fatalf("Validate() = %v, want a program error", err)
			}
		})
	}
}
