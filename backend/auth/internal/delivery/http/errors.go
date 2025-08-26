package http

import (
	"fmt"
	"net/http"
)

// logError generic helper for logging an error message along
// with the current request method and URL as attributes in the log entry.
func (h *Handler) logError(r *http.Request, err error) {
	method := r.Method
	uri := r.URL.RequestURI()

	h.log.Error(err.Error(), "service", "auth", "method", method, "uri", uri)
}

// errorResponse() generic helper for sending JSON-formatted error
// messages with a given status code
func (h *Handler) errorResponse(w http.ResponseWriter, r *http.Request, status int, message any) {
	env := envelope{"error": message}

	h.logError(r, fmt.Errorf("%v", message))
	err := h.writeJSON(w, status, env, nil)
	if err != nil {
		h.logError(r, err)
		w.WriteHeader(500)
	}
}

// serverErrorResponse() used when application encounters an unexpected problem at runtime.
// It logs error and send error response to client.
func (h *Handler) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	h.logError(r, err)

	message := "the server encountered a problem and could not process your request"
	h.errorResponse(w, r, http.StatusInternalServerError, message)
}

// notFoundResponse() used to send a 404 Not Found status code and JSON response.
func (h *Handler) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "the requested resource could not be found"
	h.errorResponse(w, r, http.StatusNotFound, message)
}

// methodNotAllowedResponse() used to send a 405 Method Not Allowed status code and JSON response.
func (h *Handler) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("the requested method %s is not supported for this resourse", r.Method)
	h.errorResponse(w, r, http.StatusMethodNotAllowed, message)
}

// badRequestResponse() used to send a 400 Bad Request status code and JSON response.
func (h *Handler) badRequestResponse(w http.ResponseWriter, r *http.Request, err error) {
	h.errorResponse(w, r, http.StatusBadRequest, err.Error())
}

// failedValidationResponse used to send 422 Unprocessable Entity status code and errors messages
func (h *Handler) failedValidationResponse(w http.ResponseWriter, r *http.Request, errs map[string]string) {
	h.errorResponse(w, r, http.StatusUnprocessableEntity, errs)
}

// editConflictResponse used to send 409 StatusConflict status code and JSON response.
func (h *Handler) editConflictResponse(w http.ResponseWriter, r *http.Request) {
	message := "unable to update the record due to an edit conflict, please try again"
	h.errorResponse(w, r, http.StatusConflict, message)
}

// rateLimitExceededResponse used to send 429 StatusTooManeRequests status code and JSON response.
func (h *Handler) rateLimitExceededResponse(w http.ResponseWriter, r *http.Request) {
	message := "rate limit exceeded"
	h.errorResponse(w, r, http.StatusTooManyRequests, message)
}

// invalidCredentialsResponse used to send 401 StatusUnauthorized status code and JSON response.
func (h *Handler) invalidCredentialsResponse(w http.ResponseWriter, r *http.Request) {
	message := "invalid authentication credentials"
	h.errorResponse(w, r, http.StatusUnauthorized, message)
}

// invalidAuthenticationTokenResponse used to send 401 StatusUnauthorized status code and JSON response.
//func (h *Handler) invalidAuthenticationTokenResponse(w http.ResponseWriter, r *http.Request) {
//	w.Header().Set("WWW-Authenticate", `Bearer`)
//
//	message := "invalid or missing authentication token"
//	h.errorResponse(w, r, http.StatusUnauthorized, message)
//}

// authenticationRequireResponse used to send 401 StatusUnauthorized status code and JSON response.
//func (h *Handler) authenticationRequireResponse(w http.ResponseWriter, r *http.Request) {
//	message := "you must be authenticated to access this resource"
//	h.errorResponse(w, r, http.StatusUnauthorized, message)
//}

// inactiveAccountResponse used to send 403 StatusForbidden status code and JSON response.
//func (h *Handler) inactiveAccountResponse(w http.ResponseWriter, r *http.Request) {
//	message := "your user account must be activated to access this resource"
//	h.errorResponse(w, r, http.StatusForbidden, message)
//}

//notPermittedResponse used to send 403 StatusForbidden status code and JSON response.
//func (h *Handler) notPermittedResponse(w http.ResponseWriter, r *http.Request) {
//	message := "your user account doesn't have the necessary permissions to access this resource"
//	h.errorResponse(w, r, http.StatusForbidden, message)
//}
