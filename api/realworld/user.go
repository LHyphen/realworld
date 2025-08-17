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
