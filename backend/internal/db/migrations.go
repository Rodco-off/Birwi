package db

import (
	"fmt"

	"github.com/Rodco-off/Birwi/internal/domain"
	"gorm.io/gorm"
)

func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Company{},
		&domain.CompanyActivity{},
		&domain.FinancialReports{},
		&domain.CompanyMetrics{},
		&domain.Security{},
		&domain.SecurityMetrics{},
		&domain.QueueTask{},
	)
}

func Migrate(db *gorm.DB) error {
	if err := db.Exec("SELECT pg_advisory_lock(11111)").Error; err != nil {
		return fmt.Errorf("failed to acquire migration lock: %w", err)
	}

	defer db.Exec("SELECT pg_advisory_unlock(11111)")

	err := autoMigrate(db)
	if err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_queue_take
         ON queue_tasks (status, priority, scheduled_at)
         WHERE status = 'pending'`,

		`CREATE UNIQUE INDEX IF NOT EXISTS uniq_pending_company
         ON queue_tasks ((payload->>'emitter_id'))
         WHERE type = 'find_company' AND status = 'pending'`,

		`CREATE INDEX IF NOT EXISTS idx_queue_type_status
         ON queue_tasks (type, status)`,
	}
	for _, sql := range indexes {
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("db: index: %w", err)
		}
	}
	return nil
}
