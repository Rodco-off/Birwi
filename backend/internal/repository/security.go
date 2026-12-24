package repository

import (
	"github.com/Rodco-off/Birwi/internal/domain"
	"gorm.io/gorm"
)

type SecurityRepository struct {
	db *gorm.DB
}

func NewSecurityRepository(db *gorm.DB) *SecurityRepository {
	return &SecurityRepository{db: db}
}

func (repo *SecurityRepository) Create(sub *domain.Security) error {
	return repo.db.Create(sub).Error
}

func (repo *SecurityRepository) Update(sub *domain.Security) error {
	return repo.db.Save(sub).Error
}

func (repo *SecurityRepository) CheckHaveSecurity(ticker string) bool {
	var security domain.Security
	err := repo.db.First(&security, "ticker = ?", ticker).Error
	if err != nil {
		return false
	}

	return true
}

func (r *SecurityRepository) LinkToCompany(companyID uint, emitterID uint) error {
	return r.db.
		Model(&domain.Security{}).
		Where(&domain.Security{MoexEmitterID: &emitterID}).
		Where("company_id IS NULL").
		Update("company_id", companyID).Error
}
