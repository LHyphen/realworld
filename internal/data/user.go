package data

import (
	"github.com/LHyphen/realworld/internal/data/model"
	"log/slog"
	"xorm.io/xorm"
)

type UserRepo struct {
	log *slog.Logger
	db  *xorm.Engine
}

func NewUserRepo(logger *slog.Logger, data *Data) *UserRepo {
	repo := &UserRepo{
		log: logger.With("module", "data/UserRepo"),
		db:  data.db,
	}
	if err := repo.db.Sync2(model.User{}); err != nil {
		repo.log.Error(err.Error())
	}
	return repo
}
