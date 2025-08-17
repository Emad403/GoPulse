package errors

import (
	"encoding/json"
	"net/http"
	"time"
)

// ErrorResponse represents the structure of error responses sent to clients
type ErrorResponse struct {
	Error     string                 `json:"error"`
	Code      string                 `json:"code"`
	Message   string                 `json:"message"`
	Details   string                 `json:"details,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	TraceID   string                 `json:"traceId,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// ValidationErrorResponse represents validation error details
type ValidationErrorResponse struct {
	ErrorResponse
	ValidationErrors []ValidationFieldError `json:"validationErrors,omitempty"`
}

// ValidationFieldError represents a single field validation error
type ValidationFieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   string `json:"value,omitempty"`
}

// WriteErrorResponse writes an AppError as an HTTP response
func WriteErrorResponse(w http.ResponseWriter, appErr *AppError) {
	WriteErrorResponseWithTraceID(w, appErr, "")
}

// WriteErrorResponseWithTraceID writes an AppError as an HTTP response with trace ID
func WriteErrorResponseWithTraceID(w http.ResponseWriter, appErr *AppError, traceID string) {
	response := ErrorResponse{
		Error:     appErr.Type.String(),
		Code:      appErr.Code,
		Message:   appErr.Message,
		Details:   appErr.Details,
		Timestamp: appErr.Timestamp,
		TraceID:   traceID,
	}

	// Set appropriate HTTP status code
	statusCode := appErr.GetHTTPStatus()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	// Encode and write response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		// Fallback to plain text if JSON encoding fails
		http.Error(w, appErr.Error(), statusCode)
	}
}

// WriteValidationErrorResponse writes validation errors as an HTTP response
func WriteValidationErrorResponse(w http.ResponseWriter, fieldErrors []ValidationFieldError, traceID string) {
	appErr := ValidationError("api", "multiple_fields", "Validation failed for multiple fields")

	response := ValidationErrorResponse{
		ErrorResponse: ErrorResponse{
			Error:     appErr.Type.String(),
			Code:      appErr.Code,
			Message:   appErr.Message,
			Details:   appErr.Details,
			Timestamp: appErr.Timestamp,
			TraceID:   traceID,
		},
		ValidationErrors: fieldErrors,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Validation failed", http.StatusBadRequest)
	}
}

// WriteGenericErrorResponse writes a generic error response
func WriteGenericErrorResponse(w http.ResponseWriter, statusCode int, message string, traceID string) {
	response := ErrorResponse{
		Error:     "generic_error",
		Code:      "GENERIC_ERROR",
		Message:   message,
		Timestamp: time.Now(),
		TraceID:   traceID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, message, statusCode)
	}
}

// String returns the string representation of ErrorType
func (et ErrorType) String() string {
	return string(et)
}

// RecoverFromPanic recovers from panics and writes an appropriate error response
func RecoverFromPanic(w http.ResponseWriter, traceID string) {
	if r := recover(); r != nil {
		appErr := InternalError("api", "panic_recovery",
			&PanicError{Value: r})

		// Log the panic for debugging
		// Note: In a real implementation, you'd use the logging package here

		WriteErrorResponseWithTraceID(w, appErr, traceID)
	}
}

// PanicError wraps panic values as errors
type PanicError struct {
	Value interface{}
}

func (e *PanicError) Error() string {
	return "panic occurred"
}

// ErrorHandler is a middleware function type for handling errors
type ErrorHandler func(http.ResponseWriter, *http.Request, *AppError)

// DefaultErrorHandler is the default error handling middleware
func DefaultErrorHandler(w http.ResponseWriter, r *http.Request, appErr *AppError) {
	traceID := getTraceIDFromRequest(r)
	WriteErrorResponseWithTraceID(w, appErr, traceID)
}

// getTraceIDFromRequest extracts trace ID from request headers or context
func getTraceIDFromRequest(r *http.Request) string {
	// Try to get from header first
	if traceID := r.Header.Get("X-Trace-ID"); traceID != "" {
		return traceID
	}

	// Try to get from context
	if traceID := r.Context().Value("traceId"); traceID != nil {
		if id, ok := traceID.(string); ok {
			return id
		}
	}

	return ""
}

// HTTPErrorWrapper wraps HTTP handlers to provide error handling
func HTTPErrorWrapper(handler func(w http.ResponseWriter, r *http.Request) *AppError) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer RecoverFromPanic(w, getTraceIDFromRequest(r))

		if appErr := handler(w, r); appErr != nil {
			DefaultErrorHandler(w, r, appErr)
		}
	}
}

// GinErrorWrapper wraps Gin handlers to provide error handling (if using Gin)
// This would be used with the Gin framework if it's being used
func GinErrorWrapper(handler func(c interface{}) *AppError) interface{} {
	// This is a placeholder - actual implementation would depend on Gin's context type
	// return gin.HandlerFunc(func(c *gin.Context) {
	//     if appErr := handler(c); appErr != nil {
	//         WriteErrorResponseWithTraceID(c.Writer, appErr, getTraceIDFromGinContext(c))
	//         c.Abort()
	//     }
	// })
	return handler
}
