package realworld

import (
	"context"
	"github.com/gorilla/mux"
)

type UserServer interface {
	RegisterRoutes(r *mux.Router)
	UserLogin(ctx context.Context, req *UserLoginRequest) (*UserLoginReply, error)
	UserRegister(ctx context.Context, req *UserRegisterRequest) (*UserRegisterReply, error)
	GetCurrentUser(ctx context.Context, req *GetCurrentUserRequest) (*GetCurrentUserReply, error)
	UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UpdateUserReply, error)
}

type User struct {
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
	Token    string `json:"token,omitempty"`
	Username string `json:"username,omitempty"`
	Bio      string `json:"bio,omitempty"`
	Image    string `json:"image,omitempty"`
}

type UserLoginRequest struct {
	User User `json:"user"`
}

type UserLoginReply struct {
	User User `json:"user"`
}

type UserRegisterRequest struct {
	User User `json:"user"`
}

type UserRegisterReply struct {
	User User `json:"user"`
}

type GetCurrentUserRequest struct{}

type GetCurrentUserReply struct {
	User User `json:"user"`
}

type UpdateUserRequest struct {
	User User `json:"user"`
}

type UpdateUserReply struct {
	User User `json:"user"`
}
