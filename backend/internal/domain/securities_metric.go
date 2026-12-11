package domain

import "time"

type SecurityMetrics struct {
	ID         uint `gorm:"primaryKey"`
	SecurityID uint `gorm:"column:security_id;not null;uniqueIndex:idx_security_date"`

	CurrentPrice  *float64 `gorm:"type:numeric"`
	PrevPrice     *float64 `gorm:"type:numeric"`
	ChangePercent *float64 `gorm:"type:numeric"`
	Volume        *int     `gorm:"type:numeric"`
	PE            *float64 `gorm:"type:numeric"`
	PB            *float64 `gorm:"type:numeric"`
	PS            *float64 `gorm:"type:numeric"`
	DividendYield *float64 `gorm:"type:numeric"`
	NAV           *float64 `gorm:"type:numeric"`
	AUM           *float64 `gorm:"type:numeric"`

	QuoteUpdatedAt *time.Time `gorm:"type:timestamptz"`
	CalculatedAt   time.Time  `gorm:"type:timestamptz;not null;uniqueIndex:idx_security_date"`

	Security Security `gorm:"foreignKey:SecurityID;references:ID"`
}
