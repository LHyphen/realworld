package data

import (
	"github.com/LHyphen/realworld/internal/conf"
	_ "github.com/mattn/go-sqlite3"
	"log/slog"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

type Data struct {
	log *slog.Logger
	db  *xorm.Engine
}

func NewData(logger *slog.Logger, db *xorm.Engine) (*Data, func(), error) {
	data := &Data{
		log: logger.With("module", "data/Data"),
		db:  db,
	}
	return data, func() {
		if data.db != nil {
			data.db.Close()
		}
	}, nil
}

func NewDatabase(cfg *conf.Bootstrap) (*xorm.Engine, error) {
	engine, err := xorm.NewEngine(cfg.Data.Database.Driver, cfg.Data.Database.Source)
	if err != nil {
		return nil, err
	}
	engine.SetMapper(names.LintGonicMapper)
	return engine, nil
}
