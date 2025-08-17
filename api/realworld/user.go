package realworld

import (
	"context"
	"github.com/gorilla/mux"
)

type UserServer interface {
	RegisterRoutes(r *mux.Router)
	GetUserInfo(ctx context.Context, req *GetUserInfoRequest) (*GetUserInfoReply, error)
}

type GetUserInfoRequest struct {
	UserID int
}
type GetUserInfoReply struct {
	Username string `json:"username"`
}
