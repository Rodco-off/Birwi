package domain

import "time"

type Company struct {
	ID           uint      `gorm:"PrimaryKey; index; autoIncrement"`
	Name         string    `gorm:"type: string; not null; index"`
	DateFounded  time.Time `gorm:"type: date; not null"`
	Country      string    `gorm:"type: string; not null"`
	CompanyType  string    `gorm:"type: string; not null"`
	CompanyOwner string    `gorm:"type: string; not null"`
	Address      string    `gorm:"type: string; not null"`
	INN          uint      `gorm:"type: uint; not null; index"`
}
