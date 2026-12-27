package domain

import (
	"time"

	"gorm.io/datatypes"
)

type Company struct {
	ID uint `gorm:"primaryKey;autoIncrement"`

	INN               *string                     `gorm:"type:varchar(12);uniqueIndex"`
	OGRN              *string                     `gorm:"type:varchar(15);uniqueIndex"`
	KPP               *string                     `gorm:"type:varchar(9);uniqueIndex"`
	Name              *string                     `gorm:"type:text"`
	ShortName         *string                     `gorm:"type:text"`
	Address           *string                     `gorm:"type:text"`
	Website           *string                     `gorm:"type:text"`
	Phone             datatypes.JSONSlice[string] `gorm:"type:jsonb"`
	Email             datatypes.JSONSlice[string] `gorm:"type:jsonb"`
	Status            *string                     `gorm:"type:text"`
	RegionCode        *string                     `gorm:"type:varchar(3)"`
	RegionName        *string                     `gorm:"type:text"`
	OKOPFCode         *string                     `gorm:"type:varchar(10)"`
	OKOPFName         *string                     `gorm:"type:text"`
	MoexEmitterID     *uint                       `gorm:"type:bigint;uniqueIndex"`
	IsSanctioned      *bool                       `gorm:"type:boolean"`
	IsIllegalFinance  *bool                       `gorm:"type:boolean"`
	HasDisqualified   *bool                       `gorm:"type:boolean"`
	HasMassManagement *bool                       `gorm:"type:boolean"`
	HasMassFounders   *bool                       `gorm:"type:boolean"`

	RegistrationDate *time.Time `gorm:"type:date"`

	Securities        []Security         `gorm:"foreignKey:CompanyID;references:ID"`
	FinancialReports  []FinancialReports `gorm:"foreignKey:CompanyID;references:ID"`
	CompanyMetrics    []CompanyMetrics   `gorm:"foreignKey:CompanyID;references:ID"`
	CompanyActivities []CompanyActivity  `gorm:"foreignKey:CompanyID;references:ID"`
}
