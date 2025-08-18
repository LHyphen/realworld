package service

import (
	"context"
	"errors"
	"github.com/LHyphen/realworld/internal/server/middleware"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
	"log/slog"

	api "github.com/LHyphen/realworld/api/realworld"
	"github.com/LHyphen/realworld/internal/conf"
	"github.com/LHyphen/realworld/internal/data"
	"github.com/LHyphen/realworld/internal/data/model"
	"github.com/LHyphen/realworld/internal/server/handler"
	"github.com/LHyphen/realworld/pkg/jwt"
)

var _ api.UserServer = (*UserService)(nil)

type UserService struct {
	log            *slog.Logger
	cfg            *conf.Bootstrap
	userRepo       *data.UserRepo
	jwtClient      *jwt.Client
	userFollowRepo *data.UserFollowRepo
}

func NewUserService(logger *slog.Logger, cfg *conf.Bootstrap, userRepo *data.UserRepo, userFollowRepo *data.UserFollowRepo, jwtClient *jwt.Client) *UserService {
	svc := &UserService{
		log:            logger.With("module", "service/User"),
		cfg:            cfg,
		userRepo:       userRepo,
		jwtClient:      jwtClient,
		userFollowRepo: userFollowRepo,
	}

	return svc
}

func (this *UserService) RegisterRoutes(r *mux.Router) {
	handler.Post(r, "/api/users/login", this.UserLogin)
	handler.Post(r, "/api/users", this.UserRegister)
	handler.Get(r, "/api/user", this.GetCurrentUser)
	handler.Put(r, "/api/user", this.UpdateUser)
	handler.Get(r, "/api/profiles/{username}", this.GetProfile)
	handler.Post(r, "/api/profiles/{username}/follow", this.FollowUser)
	handler.Delete(r, "/api/profiles/{username}/follow", this.UnfollowUser)
}

func (this *UserService) UserLogin(ctx context.Context, req *api.UserLoginRequest) (*api.UserLoginReply, error) {
	resp := new(api.UserLoginReply)

	if req.User == nil {
		return resp, errors.New("user is nil")
	}
	if req.User.Email == "" {
		return nil, errors.New("email is empty")
	}
	if req.User.Password == "" {
		return nil, errors.New("password is empty")
	}

	m := this.userRepo.GetByEmail(req.User.Email)
	if m == nil {
		return nil, errors.New("user not found")
	}

	err := bcrypt.CompareHashAndPassword([]byte(m.Password), []byte(req.User.Password))
	if err != nil {
		return nil, errors.New("wrong password")
	}

	token, _, err := this.jwtClient.NewToken(m.ID)
	if err != nil {
		this.log.Error("new token error", "error", err, "email", req.User.Email)
		return nil, errors.New("token gen error")
	}

	resp.User = &api.User{
		Email:    m.Email,
		Token:    token,
		Username: m.Username,
		Bio:      m.Bio,
		Image:    m.Image,
	}
	return resp, nil
}

func (this *UserService) UserRegister(ctx context.Context, req *api.UserRegisterRequest) (*api.UserRegisterReply, error) {
	resp := new(api.UserRegisterReply)

	if req.User == nil {
		return nil, errors.New("user is nil")
	}
	if req.User.Email == "" {
		return nil, errors.New("email is empty")
	} else {
		if m := this.userRepo.GetByEmail(req.User.Email); m != nil {
			return nil, errors.New("user is exist")
		}
	}
	if req.User.Password == "" {
		return nil, errors.New("password is empty")
	}
	if req.User.Username == "" {
		return nil, errors.New("username is empty")
	} else {
		if m := this.userRepo.GetByUsername(req.User.Email); m != nil {
			return nil, errors.New("user is exist")
		}
	}

	password, _ := bcrypt.GenerateFromPassword([]byte(req.User.Password), bcrypt.DefaultCost)

	m := &model.User{
		Email:    req.User.Email,
		Username: req.User.Username,
		Password: string(password),
	}

	err := this.userRepo.Insert(m)
	if err != nil {
		this.log.Error("insert user error", "error", err, "email", req.User.Email)
		return nil, errors.New("db error")
	}

	token, _, err := this.jwtClient.NewToken(m.ID)
	if err != nil {
		this.log.Error("new token error", "error", err, "email", req.User.Email)
		return nil, errors.New("token gen error")
	}

	resp.User = &api.User{
		Email:    m.Email,
		Token:    token,
		Username: m.Username,
		Bio:      "",
		Image:    "",
	}
	return resp, nil
}

func (this *UserService) GetCurrentUser(ctx context.Context, req *api.GetCurrentUserRequest) (*api.GetCurrentUserReply, error) {
	resp := new(api.GetCurrentUserReply)

	userId := middleware.GetUserId(ctx)

	m := this.userRepo.GetById(userId)
	if m == nil {
		return nil, errors.New("user not found")
	}

	resp.User = &api.User{
		Email:    m.Email,
		Token:    "",
		Username: m.Username,
		Bio:      m.Bio,
		Image:    m.Image,
	}

	return resp, nil
}

func (this *UserService) UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.UpdateUserReply, error) {
	resp := new(api.UpdateUserReply)

	userId := middleware.GetUserId(ctx)

	m := this.userRepo.GetById(userId)
	if m == nil {
		return nil, errors.New("user not found")
	}

	if req.User.Email != "" {
		m.Email = req.User.Email
	}
	if req.User.Username != "" {
		m.Username = req.User.Username
	}
	m.Bio = req.User.Bio
	m.Image = req.User.Image

	if err := bcrypt.CompareHashAndPassword([]byte(m.Password), []byte(req.User.Password)); err != nil {
		password, err := bcrypt.GenerateFromPassword([]byte(req.User.Password), bcrypt.DefaultCost)
		if err != nil {
			this.log.Error("bcrypt error", "error", err, "password", req.User.Password)
			return nil, err
		}
		m.Password = string(password)
	}

	this.userRepo.Update(m)

	resp.User = &api.User{
		Email:    m.Email,
		Token:    "",
		Username: m.Username,
		Bio:      m.Bio,
		Image:    m.Image,
	}

	return resp, nil
}

func (this *UserService) GetProfile(ctx context.Context, req *api.GetProfileRequest) (*api.GetProfileReply, error) {
	resp := new(api.GetProfileReply)

	userInfo := this.userRepo.GetByUsername(req.Username)
	if userInfo == nil {
		return nil, errors.New("profile not found")
	}

	profile := &api.Profile{
		Username: userInfo.Username,
		Bio:      userInfo.Bio,
		Image:    userInfo.Image,
	}

	userId := middleware.GetUserId(ctx)
	if userId != 0 {
		isFollow := this.userFollowRepo.IsFollow(userId, userInfo.ID)
		profile.Following = isFollow
	}

	resp.Profile = profile
	return resp, nil
}

func (this *UserService) FollowUser(ctx context.Context, req *api.FollowUserRequest) (*api.FollowUserReply, error) {
	resp := new(api.FollowUserReply)

	userId := middleware.GetUserId(ctx)
	if userId == 0 {
		return nil, errors.New("authentication exception")
	}

	targetUser := this.userRepo.GetByUsername(req.Username)
	if targetUser == nil {
		return nil, errors.New("user not found")
	}

	uf := this.userFollowRepo.GetUserFollow(userId, targetUser.ID)
	if uf == nil {
		this.userFollowRepo.Insert(&model.UserFollow{
			UserId:     userId,
			FollowerId: targetUser.ID,
		})
	}

	profile := &api.Profile{
		Username:  targetUser.Username,
		Bio:       targetUser.Bio,
		Image:     targetUser.Image,
		Following: true,
	}

	resp.Profile = profile
	return resp, nil
}

func (this *UserService) UnfollowUser(ctx context.Context, req *api.UnfollowUserRequest) (*api.UnfollowUserReply, error) {
	resp := new(api.UnfollowUserReply)

	userId := middleware.GetUserId(ctx)
	if userId == 0 {
		return nil, errors.New("authentication exception")
	}

	targetUser := this.userRepo.GetByUsername(req.Username)
	if targetUser == nil {
		return nil, errors.New("user not found")
	}

	uf := this.userFollowRepo.GetUserFollow(userId, targetUser.ID)
	if uf != nil {
		this.userFollowRepo.Delete(uf)
	}

	profile := &api.Profile{
		Username:  targetUser.Username,
		Bio:       targetUser.Bio,
		Image:     targetUser.Image,
		Following: false,
	}

	resp.Profile = profile
	return resp, nil
}
