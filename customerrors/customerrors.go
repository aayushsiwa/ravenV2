package customerrors

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ValidationErrorResponse standardizes API validation responses
type ValidationErrorResponse struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// CustomErrors converts bind + JSON parsing errors into user-friendly messages
func CustomErrors(err error) []ValidationErrorResponse {
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		var out []ValidationErrorResponse

		for _, fieldErr := range validationErrors {
			out = append(out, ValidationErrorResponse{
				Field:   strings.ToLower(fieldErr.Field()),
				Message: validationMessage(fieldErr),
			})
		}

		return out
	}

	// Graceful handling for malformed/empty JSON
	switch {
	case errors.Is(err, io.EOF):
		return []ValidationErrorResponse{
			{
				Field:   "request",
				Message: "request body cannot be empty",
			},
		}

	case strings.Contains(err.Error(), "unexpected EOF"):
		return []ValidationErrorResponse{
			{
				Field:   "request",
				Message: "malformed JSON payload",
			},
		}

	case strings.Contains(err.Error(), "cannot unmarshal"):
		return []ValidationErrorResponse{
			{
				Field:   "request",
				Message: humanizeUnmarshalError(err.Error()),
			},
		}

	case isJSONSyntaxError(err):
		return []ValidationErrorResponse{
			{
				Field:   "request",
				Message: "invalid JSON syntax",
			},
		}

	default:
		return []ValidationErrorResponse{
			{
				Field:   "request",
				Message: "invalid request payload",
			},
		}
	}
}

func validationMessage(fe validator.FieldError) string {
	field := strings.ToLower(fe.Field())

	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)

	case "min":
		if fe.Param() == "1" {
			return fmt.Sprintf("%s must have at least one item", field)
		}
		return fmt.Sprintf("%s must be at least %s characters long", field, fe.Param())

	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", field, fe.Param())

	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, fe.Param())

	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)

	case "feedpath":
		return fmt.Sprintf("%s is not a valid feed path", field)

	case "username":
		return fmt.Sprintf("%s must be 3-32 characters and contain only letters, numbers, underscores, hyphens, and dots", field)

	case "password":
		return fmt.Sprintf("%s must be 8-128 characters and contain uppercase, lowercase, digit, and special character", field)

	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// Detect syntax issues like invalid character, bad commas, etc.
func isJSONSyntaxError(err error) bool {
	var syntaxErr *json.SyntaxError
	var unmarshalTypeErr *json.UnmarshalTypeError

	return errors.As(err, &syntaxErr) ||
		errors.As(err, &unmarshalTypeErr)
}

// Makes "cannot unmarshal number into Go struct field Username of type string"
// more readable
func humanizeUnmarshalError(raw string) string {
	raw = strings.ToLower(raw)

	switch {
	case strings.Contains(raw, "string"):
		return "one or more fields have invalid text values"

	case strings.Contains(raw, "number"):
		return "one or more fields have invalid numeric values"

	case strings.Contains(raw, "bool"):
		return "one or more fields have invalid boolean values"

	default:
		return "invalid field type in request body"
	}
}
