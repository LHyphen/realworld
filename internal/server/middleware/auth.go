package middleware

import (
	"context"
	"github.com/LHyphen/realworld/internal/conf"
	"github.com/LHyphen/realworld/pkg/jwt"
	"github.com/gorilla/mux"
	"net/http"
	"strconv"
	"strings"
)

func NewJwtClient(cfg *conf.Bootstrap) *jwt.Client {
	return jwt.NewClient(cfg.Jwt.Secret, cfg.Jwt.Expire)
}

func Auth(jwtClient *jwt.Client) mux.MiddlewareFunc {

	notAuth := mux.NewRouter()
	notAuth.Path("/api/users/login").Methods("POST")
	notAuth.Path("/api/users").Methods("POST")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ex := notAuth.Match(r, &mux.RouteMatch{})
			if ex {
				next.ServeHTTP(w, r)
				return
			}

			tokenString := r.Header.Get("Authorization")
			if tokenString == "" {
				unauthorized(w)
				return
			}

			tokenString, ex = strings.CutPrefix(tokenString, "Token ")
			if !ex {
				unauthorized(w)
				return
			}

			userIdStr, _, err := jwtClient.Parse(tokenString)
			if err != nil {
				unauthorized(w)
				return
			}

			r = r.WithContext(context.WithValue(r.Context(), "userId", userIdStr))
			next.ServeHTTP(w, r)
		})
	}
}

func unauthorized(w http.ResponseWriter) {
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"message":"unauthorized"}`))
}

func GetUserId(ctx context.Context) int64 {
	val := ctx.Value("userId")
	switch v := val.(type) {
	case string:
		id, _ := strconv.ParseInt(v, 10, 64)
		return id
	default:
		return 0
	}
}
