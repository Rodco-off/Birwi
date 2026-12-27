package repository

import (
	"github.com/Rodco-off/Birwi/internal/domain"
	"gorm.io/gorm"
)

type CompanyActivityRepository struct {
	db *gorm.DB
}

func NewCompanyActivityRepository(db *gorm.DB) *CompanyActivityRepository {
	return &CompanyActivityRepository{db: db}
}

func (repo *CompanyActivityRepository) Create(activity *domain.CompanyActivity) error {
	return repo.db.Create(activity).Error
}
