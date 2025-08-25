package server

import (
	api "github.com/LHyphen/realworld/api/realworld"
	"github.com/LHyphen/realworld/internal/conf"
	"github.com/LHyphen/realworld/internal/server/middleware"
	"github.com/LHyphen/realworld/internal/service"
	"github.com/LHyphen/realworld/pkg/jwt"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"log/slog"
	"net/http"
	"time"
)

func NewHttpServer(logger *slog.Logger, cfg *conf.Bootstrap, jwtClient *jwt.Client,
	userService *service.UserService,
) *http.Server {

	router := mux.NewRouter()

	// cors
	cors := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization", "Origin", "User-Agent", "X-Forwarded-For", "X-Forward-Port"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}),
		handlers.MaxAge(600),
	)

	// 中间件
	router.Use(
		cors,
		handlers.RecoveryHandler(),
		middleware.Auth(jwtClient),
		// TODO 请求超时处理
	)

	// 注册路由
	api.RegisterUser(router, userService)

	// Declare Server config
	server := &http.Server{
		Addr:         cfg.Server.Http.Addr,
		Handler:      router,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
