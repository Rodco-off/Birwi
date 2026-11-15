package repository

import (
	"github.com/Rodco-off/Birwi/internal/domain"
	"gorm.io/gorm"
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
	return repo.db.Save(sub).Error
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
