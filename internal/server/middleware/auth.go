package middleware

import (
	"github.com/gorilla/mux"
	"net/http"
)

func Auth() mux.MiddlewareFunc {
	return func(h http.Handler) http.Handler {
		// TODO
		return h
	}
}
