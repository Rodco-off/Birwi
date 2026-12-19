package repository

import (
	"github.com/Rodco-off/Birwi/internal/domain"
	"gorm.io/gorm"
)

type SecurityMetricsRepository struct {
	db *gorm.DB
}

func NewSecurityMetricsRepository(db *gorm.DB) *SecurityMetricsRepository {
	return &SecurityMetricsRepository{db: db}
}

func (repo *SecurityMetricsRepository) Create(metrics *domain.SecurityMetrics) error {
	return repo.db.Create(metrics).Error
}

func (repo *SecurityMetricsRepository) Update(metrics *domain.SecurityMetrics) error {
	return repo.db.Save(metrics).Error
}
