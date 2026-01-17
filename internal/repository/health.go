package repository

import (
	"gorm.io/gorm"
)

type HealthRepository interface {
	Check() error
}

type healthRepositoryImpl struct {
	db *gorm.DB
}

func NewHealthRepository(db *gorm.DB) HealthRepository {
	return &healthRepositoryImpl{
		db: db,
	}
}

func (r *healthRepositoryImpl) Check() error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}

	err = sqlDB.Ping()
	if err != nil {
		return err
	}

	return nil
}
