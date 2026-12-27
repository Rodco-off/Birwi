package repository

import (
	"fmt"

	"github.com/Rodco-off/Birwi/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CompanyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) *CompanyRepository {
	return &CompanyRepository{db: db}
}

func (repo *CompanyRepository) Create(sub *domain.Company) error {
	return repo.db.Create(sub).Error
}

func (repo *CompanyRepository) Update(sub *domain.Company) error {
	if sub.ID == 0 {
		return fmt.Errorf("company ID is zero")
	}
	if sub.MoexEmitterID == nil {
		return fmt.Errorf("company MoexEmitterID is nil")
	}
	return repo.db.Model(&domain.Company{}).Where("id = ?", sub.ID).Updates(sub).Error
}

func (repo *CompanyRepository) GetByName(name string) (*domain.Company, error) {
	var company domain.Company
	if err := repo.db.Where("name = ?", name).First(&company).Error; err != nil {
		return nil, err
	}
	return &company, nil
}

func (repo *CompanyRepository) GetByINN(inn uint) (*domain.Company, error) {
	var company domain.Company
	if err := repo.db.Where("INN = ?", inn).First(&company).Error; err != nil {
		return nil, err
	}
	return &company, nil
}

func (repo *CompanyRepository) GetByCompanyType(companyType string) (*[]domain.Company, error) {
	var companies []domain.Company
	if err := repo.db.Where("company_type = ?", companyType).Find(&companies).Error; err != nil {
		return nil, err
	}
	return &companies, nil
}

func (r *CompanyRepository) Upsert(company *domain.Company) error {
	if company.MoexEmitterID == nil {
		return r.db.Create(company).Error
	}

	err := r.db.Clauses(
		clause.OnConflict{
			Columns: []clause.Column{{Name: "moex_emitter_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"name", "short_name", "inn", "ogrn", "status", "updated_at",
			}),
		},
		clause.Returning{},
	).Create(company).Error
	if err != nil {
		return err
	}

	if company.ID == 0 {
		var existing domain.Company
		if err := r.db.Where("moex_emitter_id = ?", *company.MoexEmitterID).
			First(&existing).Error; err != nil {
			return err
		}
		company.ID = existing.ID
	}
	return nil
}
