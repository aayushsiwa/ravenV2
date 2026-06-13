package customerrors

import (
	"regexp"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var (
	validateOnce sync.Once
)

// InitializeValidators registers custom validators with Gin's binding validator
// This should be called once during application startup
func InitializeValidators() {
	validateOnce.Do(func() {
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			_ = v.RegisterValidation("username", usernameValidator)
			_ = v.RegisterValidation("password", passwordValidator)
		}
	})
}

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-\.]+$`)

func usernameValidator(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	if len(username) < 3 || len(username) > 32 {
		return false
	}
	return usernameRegex.MatchString(username)
}

var (
	upperRegex   = regexp.MustCompile(`[A-Z]`)
	lowerRegex   = regexp.MustCompile(`[a-z]`)
	numberRegex  = regexp.MustCompile(`\d`)
	specialRegex = regexp.MustCompile(`[@$!%*?&._\-]`)
)

func passwordValidator(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	// Length check
	if len(password) < 8 || len(password) > 128 {
		return false
	}

	// Must contain at least one uppercase, lowercase, number, and special character
	return upperRegex.MatchString(password) &&
		lowerRegex.MatchString(password) &&
		numberRegex.MatchString(password) &&
		specialRegex.MatchString(password)
}
