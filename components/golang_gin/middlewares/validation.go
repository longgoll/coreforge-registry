package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// AppValidator wraps go-playground/validator for use with Gin.
// Use this for custom validation beyond Gin's built-in binding.
//
// Usage:
//
//	v := middlewares.NewValidator()
//
//	func CreateUser(c *gin.Context) {
//	    var req CreateUserRequest
//	    if err := c.ShouldBindJSON(&req); err != nil {
//	        middlewares.HandleValidationError(c, err)
//	        return
//	    }
//	}
type AppValidator struct {
	validate *validator.Validate
}

// NewValidator creates a new AppValidator instance with custom validations.
func NewValidator() *AppValidator {
	v := validator.New()

	// Register custom validators here
	// v.RegisterValidation("custom_tag", customValidatorFunc)

	return &AppValidator{validate: v}
}

// ValidateStruct validates a struct and returns formatted errors.
func (av *AppValidator) ValidateStruct(obj interface{}) []FieldError {
	err := av.validate.Struct(obj)
	if err == nil {
		return nil
	}

	var errors []FieldError
	for _, e := range err.(validator.ValidationErrors) {
		errors = append(errors, FieldError{
			Field:   toSnakeCase(e.Field()),
			Message: formatValidationMessage(e),
		})
	}
	return errors
}

// HandleValidationError sends a structured 400 response for binding/validation errors.
func HandleValidationError(c *gin.Context, err error) {
	var errors []FieldError

	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, e := range ve {
			errors = append(errors, FieldError{
				Field:   toSnakeCase(e.Field()),
				Message: formatValidationMessage(e),
			})
		}
	} else {
		errors = append(errors, FieldError{
			Field:   "request",
			Message: err.Error(),
		})
	}

	c.AbortWithStatusJSON(http.StatusBadRequest, ValidationErrorResponse{
		Status:  400,
		Error:   "Validation Error",
		Message: "Request validation failed",
		Details: errors,
	})
}

// ──────────────────────────────────────────────────────────────
// Validation Middleware (for route groups)
// ──────────────────────────────────────────────────────────────

// ValidateBody creates a middleware that validates the JSON request body
// against the provided struct type.
//
// Usage:
//
//	type CreateUserRequest struct {
//	    Name     string `json:"name" binding:"required,min=2,max=100"`
//	    Email    string `json:"email" binding:"required,email"`
//	    Password string `json:"password" binding:"required,min=8"`
//	}
//
//	r.POST("/users", func(c *gin.Context) {
//	    var req CreateUserRequest
//	    if err := c.ShouldBindJSON(&req); err != nil {
//	        middlewares.HandleValidationError(c, err)
//	        return
//	    }
//	    // req is now validated
//	})

// ──────────────────────────────────────────────────────────────
// Response Models
// ──────────────────────────────────────────────────────────────

// ValidationErrorResponse represents a structured validation error.
type ValidationErrorResponse struct {
	Status  int          `json:"status"`
	Error   string       `json:"error"`
	Message string       `json:"message"`
	Details []FieldError `json:"details"`
}

// FieldError represents a single field validation error.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ──────────────────────────────────────────────────────────────
// Helpers
// ──────────────────────────────────────────────────────────────

func formatValidationMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return e.Field() + " is required"
	case "email":
		return "Invalid email format"
	case "min":
		return e.Field() + " must be at least " + e.Param() + " characters"
	case "max":
		return e.Field() + " must not exceed " + e.Param() + " characters"
	case "gte":
		return e.Field() + " must be greater than or equal to " + e.Param()
	case "lte":
		return e.Field() + " must be less than or equal to " + e.Param()
	case "oneof":
		return e.Field() + " must be one of: " + e.Param()
	default:
		return e.Field() + " failed validation: " + e.Tag()
	}
}

func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
