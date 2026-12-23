package app

import (
	tacenvaapp "github.com/tacenva/tacenva-core/app"
	"github.com/tacenva/tacvars-core/entity"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		return err
	}

	tacenvaapp.Migrate(db)

	return db.AutoMigrate(
		&entity.Service{},
		&entity.ServiceAccess{},
		&entity.Environment{},
		&entity.EnvironmentAccess{},
	)
}
