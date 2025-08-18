package data

import (
	"github.com/LHyphen/realworld/internal/data/model"
	"log/slog"
	"xorm.io/xorm"
)

type UserFollowRepo struct {
	log *slog.Logger
	db  *xorm.Engine
}

func NewUserFollowRepo(logger *slog.Logger, data *Data) *UserFollowRepo {
	repo := &UserFollowRepo{
		log: logger.With("module", "data/UserFollowRepo"),
		db:  data.db,
	}
	if err := repo.db.Sync2(model.UserFollow{}); err != nil {
		repo.log.Error(err.Error())
	}
	return repo
}

func (this *UserFollowRepo) Session() *xorm.Session {
	return this.db.Table("user_follow")
}

func (this *UserFollowRepo) Insert(m *model.UserFollow) error {
	_, err := this.Session().Insert(m)
	if err != nil {
		this.log.Error(err.Error())
	}
	return err
}

func (this *UserFollowRepo) IsFollow(userId int64, followerId int64) bool {
	ex, err := this.Session().Where("user_id=? and follower_id=?", userId, followerId).Exist(new(model.UserFollow))
	if err != nil {
		this.log.Error(err.Error())
	}
	return ex
}

func (this *UserFollowRepo) GetUserFollow(userId int64, followerId int64) (m *model.UserFollow) {
	m = new(model.UserFollow)
	ex, err := this.Session().Where("user_id=? and follower_id=?", userId, followerId).Get(m)
	if err != nil || !ex {
		return nil
	}
	return
}

func (this *UserFollowRepo) Delete(m *model.UserFollow) error {
	_, err := this.Session().Where("id=?", m.ID).Delete(new(model.UserFollow))
	if err != nil {
		this.log.Error(err.Error())
	}
	return err
}
