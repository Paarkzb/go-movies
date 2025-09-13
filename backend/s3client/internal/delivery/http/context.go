package http

import (
	"context"
	"net/http"
)

type contextKey string

const userIDContextKey = contextKey("userID")

// contextSetUser returns a new copy of the request with the provided User struct added to the context.
func (h *Handler) contextSetUserID(r *http.Request, userID int) *http.Request {
	ctx := context.WithValue(r.Context(), userIDContextKey, userID)
	return r.WithContext(ctx)
}

// contextGetUser retrieves the User struct from the request context.
//func (h *Handler) contextGetUserID(r *http.Request) int {
//	userID, ok := r.Context().Value(userIDContextKey).(int)
//	if !ok {
//		panic("missing userID value in request context")
//	}
//
//	return userID
//}
