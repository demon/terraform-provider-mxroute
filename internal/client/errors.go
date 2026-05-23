package client

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type APIError struct {
	Code       string
	Message    string
	Field      string
	HTTPStatus int
}

func (e *APIError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s (%s): %s", e.Code, e.Field, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func decodeAPIError(resp *http.Response) error {
	var env struct {
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Field   string `json:"field"`
		} `json:"error"`
	}
	// A malformed body shouldn't mask the HTTP status, but it shouldn't be
	// silently swallowed either — surface it in the message for debuggability.
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return &APIError{
			Code:       "UNKNOWN",
			Message:    fmt.Sprintf("HTTP %d (failed to decode error body: %v)", resp.StatusCode, err),
			HTTPStatus: resp.StatusCode,
		}
	}
	if env.Error != nil {
		return &APIError{
			Code:       env.Error.Code,
			Message:    env.Error.Message,
			Field:      env.Error.Field,
			HTTPStatus: resp.StatusCode,
		}
	}
	return &APIError{
		Code:       "UNKNOWN",
		Message:    fmt.Sprintf("HTTP %d", resp.StatusCode),
		HTTPStatus: resp.StatusCode,
	}
}
