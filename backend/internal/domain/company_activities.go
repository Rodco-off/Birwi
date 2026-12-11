package domain

type CompanyActivity struct {
	ID uint `gorm:"primaryKey"`

	OkvedCode    *string `gorm:"type:varchar(10)"`
	ActivityType *string `gorm:"type:varchar(30)"`
	OkvedName    *string `gorm:"type:text"`
	IsPrimary    bool    `gorm:"type:boolean;not null"`

	CompanyID uint    `gorm:"column:company_id;not null"`
	Company   Company `gorm:"foreignKey:CompanyID;references:ID"`
}
