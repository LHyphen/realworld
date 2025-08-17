package service

import (
	"context"
	"fmt"
	api "github.com/LHyphen/realworld/api/realworld"
	"github.com/LHyphen/realworld/internal/conf"
	"github.com/LHyphen/realworld/internal/data"
	"github.com/LHyphen/realworld/internal/server/handler"
	"github.com/gorilla/mux"
	"log/slog"
)

var _ api.UserServer = (*UserService)(nil)

type UserService struct {
	log      *slog.Logger
	cfg      *conf.Bootstrap
	userRepo *data.UserRepo
}

func NewUserService(logger *slog.Logger, cfg *conf.Bootstrap, userRepo *data.UserRepo) *UserService {
	svc := &UserService{
		log:      logger.With("module", "service/User"),
		cfg:      cfg,
		userRepo: userRepo,
	}

	return svc
}

func (this *UserService) RegisterRoutes(r *mux.Router) {
	handler.Post(r, "/api/user/info", this.GetUserInfo)
}

func (this *UserService) GetUserInfo(ctx context.Context, req *api.GetUserInfoRequest) (*api.GetUserInfoReply, error) {
	resp := new(api.GetUserInfoReply)

	resp.Username = fmt.Sprint(req.UserID)

	return resp, nil
}
