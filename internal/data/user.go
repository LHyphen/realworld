package data

import (
	"log/slog"
	"xorm.io/xorm"
)

type UserRepo struct {
	log *slog.Logger
	db  *xorm.Engine
}

func NewUserRepo(logger *slog.Logger, data *Data) *UserRepo {
	return &UserRepo{
		log: logger.With("module", "data/UserRepo"),
		db:  data.db,
	}

}
