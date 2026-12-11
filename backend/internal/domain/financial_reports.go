package domain

import "time"

type FinancialReports struct {
	ID uint `gorm:"primaryKey"`

	Year   *int    `gorm:"type:int"`
	Period *string `gorm:"type:varchar(20)"`

	AccountingStandard *string  `gorm:"type:varchar(10)"`
	Revenue            *float64 `gorm:"type:numeric"`
	NetProfit          *float64 `gorm:"type:numeric"`
	EBITDA             *float64 `gorm:"type:numeric"`
	TotalAssets        *float64 `gorm:"type:numeric"`
	TotalLiabilities   *float64 `gorm:"type:numeric"`
	Equity             *float64 `gorm:"type:numeric"`
	SourceURL          *string  `gorm:"type:text"`

	PublishedAt *time.Time `gorm:"type:timestamptz"`

	CompanyID uint    `gorm:"column:company_id;not null"`
	Company   Company `gorm:"foreignKey:CompanyID;references:ID"`
}
