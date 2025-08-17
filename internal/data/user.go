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

func (this *UserRepo) Session() *xorm.Session {
	return this.db.Table("user")
}

func (this *UserRepo) Insert(m *model.User) error {
	_, err := this.Session().Insert(m)
	if err != nil {
		this.log.Error(err.Error())
	}
	return err
}

func (this *UserRepo) GetById(id int64) (m *model.User) {
	m = new(model.User)
	ex, err := this.Session().Where("id=?", id).Get(m)
	if err != nil || !ex {
		return nil
	}
	return
}

func (this *UserRepo) GetByEmail(email string) (m *model.User) {
	m = new(model.User)
	ex, err := this.Session().Where("email=?", email).Get(m)
	if err != nil || !ex {
		return nil
	}
	return
}

func (this *UserRepo) GetByUsername(username string) (m *model.User) {
	m = new(model.User)
	ex, err := this.Session().Where("username=?", username).Get(m)
	if err != nil || !ex {
		return nil
	}
	return
}

func (this *UserRepo) Update(m *model.User) error {
	_, err := this.Session().Where("id=?", m.ID).AllCols().Update(m)
	if err != nil {
		this.log.Error(err.Error())
	}
	return err
}
