package domain

import "time"

type Company struct {
	ID uint `gorm:"primaryKey;autoIncrement"`

	INN       *string `gorm:"type:varchar(12);uniqueIndex"`
	OGRN      *string `gorm:"type:varchar(15);uniqueIndex"`
	KPP       *string `gorm:"type:varchar(9);uniqueIndex"`
	Name      *string `gorm:"type:text"`
	ShortName *string `gorm:"type:text"`
	Address   *string `gorm:"type:text"`
	Website   *string `gorm:"type:text"`
	Phone     *string `gorm:"type:varchar(20)"`
	Email     *string `gorm:"type:text"`

	RegistrationDate *time.Time `gorm:"type:date"`

	Securities        []Security         `gorm:"foreignKey:CompanyID;references:ID"`
	FinancialReports  []FinancialReports `gorm:"foreignKey:CompanyID;references:ID"`
	CompanyMetrics    []CompanyMetrics   `gorm:"foreignKey:CompanyID;references:ID"`
	CompanyActivities []CompanyActivity  `gorm:"foreignKey:CompanyID;references:ID"`
}
