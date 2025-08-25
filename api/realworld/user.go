package realworld

import (
	"context"
	"github.com/LHyphen/realworld/pkg/handler"
	"github.com/gorilla/mux"
)

type UserServer interface {
	UserLogin(ctx context.Context, req *UserLoginRequest) (*UserLoginReply, error)
	UserRegister(ctx context.Context, req *UserRegisterRequest) (*UserRegisterReply, error)
	GetCurrentUser(ctx context.Context, req *GetCurrentUserRequest) (*GetCurrentUserReply, error)
	UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UpdateUserReply, error)
	GetProfile(ctx context.Context, req *GetProfileRequest) (*GetProfileReply, error)
	FollowUser(ctx context.Context, req *FollowUserRequest) (*FollowUserReply, error)
	UnfollowUser(ctx context.Context, req *UnfollowUserRequest) (*UnfollowUserReply, error)
}

func RegisterUser(r *mux.Router, s UserServer) {
	handler.Post(r, "/api/users/login", s.UserLogin)
	handler.Post(r, "/api/users", s.UserRegister)
	handler.Get(r, "/api/user", s.GetCurrentUser)
	handler.Put(r, "/api/user", s.UpdateUser)
	handler.Get(r, "/api/profiles/{username}", s.GetProfile)
	handler.Post(r, "/api/profiles/{username}/follow", s.FollowUser)
	handler.Delete(r, "/api/profiles/{username}/follow", s.UnfollowUser)
}

type User struct {
	Email    string `json:"email"`
	Token    string `json:"token"`
	Username string `json:"username"`
	Bio      string `json:"bio"`
	Image    string `json:"image"`
}

type UserLoginRequest struct {
	User *struct {
		User
		Password string `json:"password"`
	} `json:"user"`
}

type UserLoginReply struct {
	User *User `json:"user"`
}

type UserRegisterRequest struct {
	User *struct {
		User
		Password string `json:"password"`
	} `json:"user"`
}

type UserRegisterReply struct {
	User *User `json:"user"`
}

type GetCurrentUserRequest struct{}

type GetCurrentUserReply struct {
	User *User `json:"user"`
}

type UpdateUserRequest struct {
	User *struct {
		User
		Password string `json:"password"`
	} `json:"user"`
}

type UpdateUserReply struct {
	User *User `json:"user"`
}

type Profile struct {
	Username  string `json:"username"`
	Bio       string `json:"bio"`
	Image     string `json:"image"`
	Following bool   `json:"following"`
}

type GetProfileRequest struct {
	Username string `json:"username"`
}

type GetProfileReply struct {
	Profile *Profile `json:"profile"`
}

type FollowUserRequest struct {
	Username string `json:"username"`
}

type FollowUserReply struct {
	Profile *Profile `json:"profile"`
}

type UnfollowUserRequest struct {
	Username string `json:"username"`
}

type UnfollowUserReply struct {
	Profile *Profile `json:"profile"`
}
