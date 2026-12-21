package middleware

import (
	"fmt"
	"net/http"

	"github.com/Mikel-217/smafo/utils"
)

func PanicRecoverMiddleware() Middleware {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				err := recover()

				if err != nil {
					utils.RespondWithError(r.Context(), w, fmt.Errorf("%v", err), http.StatusInternalServerError)
				}
			}()
		})
	}
}
