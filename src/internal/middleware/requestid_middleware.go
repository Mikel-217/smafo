package middleware

import (
	"context"
	"net/http"
	"uuid"

	"github.com/Mikel-217/smafo/global"
)

func RequestIdMiddleware() Middleware {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestId := uuid.New()
			ctx := context.WithValue(r.Context(), global.REQUEST_ID_KEY, requestId)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
