package service

import (
	"context"
	api "github.com/LHyphen/realworld/api/realworld"
	"github.com/LHyphen/realworld/internal/conf"
	"github.com/LHyphen/realworld/internal/data"
	"github.com/LHyphen/realworld/internal/server/handler"
	"github.com/LHyphen/realworld/pkg/jwt"
	"github.com/gorilla/mux"
	"log/slog"
)

var _ api.UserServer = (*UserService)(nil)

type UserService struct {
	log       *slog.Logger
	cfg       *conf.Bootstrap
	userRepo  *data.UserRepo
	jwtClient *jwt.Client
}

func NewUserService(logger *slog.Logger, cfg *conf.Bootstrap, userRepo *data.UserRepo, jwtClient *jwt.Client) *UserService {
	svc := &UserService{
		log:       logger.With("module", "service/User"),
		cfg:       cfg,
		userRepo:  userRepo,
		jwtClient: jwtClient,
	}

	return svc
}

func (this *UserService) RegisterRoutes(r *mux.Router) {
	handler.Post(r, "/api/user/login", this.UserLogin)
	handler.Post(r, "/api/users", this.UserRegister)
	handler.Get(r, "/api/user", this.GetCurrentUser)
	handler.Put(r, "/api/user", this.UpdateUser)
}

func (this *UserService) UserLogin(ctx context.Context, req *api.UserLoginRequest) (*api.UserLoginReply, error) {
	//TODO implement me
	panic("implement me")
}

func (this *UserService) UserRegister(ctx context.Context, req *api.UserRegisterRequest) (*api.UserRegisterReply, error) {
	//TODO implement me
	panic("implement me")
}

func (this *UserService) GetCurrentUser(ctx context.Context, req *api.GetCurrentUserRequest) (*api.GetCurrentUserReply, error) {
	//TODO implement me
	panic("implement me")
}

func (this *UserService) UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.UpdateUserReply, error) {
	//TODO implement me
	panic("implement me")
}
