package domain

import (
	"time"

	"gorm.io/datatypes"
)

type QueueTask struct {
	ID          uint           `gorm:"primaryKey;type:bigint"`
	Type        string         `gorm:"type:varchar(30)"`
	Payload     datatypes.JSON `gorm:"type:jsonb"`
	Status      string         `gorm:"type:varchar(20);default:'pending';not null"`
	ScheduledAt time.Time      `gorm:"type:timestamptz;default:now();not null"`
	CreatedAt   time.Time      `gorm:"type:timestamptz;default:now();not null"`
	Priority    int            `gorm:"type:int;default:0;not null"`
	Attempts    int            `gorm:"type:int;default:0;not null"`
	LastError   *string        `gorm:"type:text"`
	UpdatedAt   time.Time      `gorm:"type:timestamptz"`
	CompletedAt *time.Time     `gorm:"type:timestamptz"`
}
