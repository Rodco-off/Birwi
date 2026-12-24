package domain

import "time"

type Security struct {
	ID uint `gorm:"primaryKey"`

	Ticker        *string    `gorm:"type:varchar(20);index:,unique,composite:idx_ticker_board"`
	BoardID       *string    `gorm:"type:varchar(20);index:,unique,composite:idx_ticker_board"`
	ISIN          *string    `gorm:"type:varchar(12);uniqueIndex"`
	Name          *string    `gorm:"type:text"`
	Type          *string    `gorm:"type:varchar(30)"`
	CurrencyID    *string    `gorm:"type:varchar(10)"`
	FaceUnit      *string    `gorm:"type:varchar(10)"`
	LotSize       *int       `gorm:"type:int"`
	FaceValue     *float64   `gorm:"type:numeric"`
	IsActive      bool       `gorm:"type:boolean;default:true"`
	MaturityDate  *time.Time `gorm:"type:date"`
	MoexEmitterID *uint      `gorm:"type:bigint"`

	SecurityMetrics []SecurityMetrics `gorm:"foreignKey:SecurityID;references:ID"`

	CompanyID *uint    `gorm:"column:company_id"`
	Company   *Company `gorm:"foreignKey:CompanyID;references:ID"`
}
