package domain

import "time"

type CompanyMetrics struct {
	ID uint `gorm:"primaryKey"`

	ROE           *float64 `gorm:"type:numeric"`
	ROA           *float64 `gorm:"type:numeric"`
	DebtToEquity  *float64 `gorm:"type:numeric"`
	DebtToEbitda  *float64 `gorm:"type:numeric"`
	PayoutRatio   *float64 `gorm:"type:numeric"`
	RevenueGrowth *float64 `gorm:"type:numeric"`

	Period       string    `gorm:"type:varchar(20);not null;uniqueIndex:idx_company_period"`
	CalculatedAt time.Time `gorm:"type:timestamptz;not null"`

	CompanyID uint    `gorm:"column:company_id;not null;uniqueIndex:idx_company_period"`
	Company   Company `gorm:"foreignKey:CompanyID;references:ID"`
}
