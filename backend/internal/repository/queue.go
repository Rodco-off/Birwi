package repository

import (
	"errors"
	"time"

	"github.com/Rodco-off/Birwi/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type QueueTaskRepository struct {
	db *gorm.DB
}

func NewQueueTaskRepository(db *gorm.DB) *QueueTaskRepository {
	return &QueueTaskRepository{db: db}
}

func (repo *QueueTaskRepository) Create(task *domain.QueueTask) error {
	return repo.db.Create(task).Error
}

func (repo *QueueTaskRepository) Update(task *domain.QueueTask) error {
	return repo.db.Save(task).Error
}

func (r *QueueTaskRepository) TakeNext() (*domain.QueueTask, error) {
	var task domain.QueueTask

	err := r.db.Transaction(func(tx *gorm.DB) error {
		err := tx.
			Clauses(clause.Locking{
				Strength: "UPDATE",
				Options:  "SKIP LOCKED",
			}).
			Where("status = ? AND scheduled_at <= now()", "pending").
			Order("priority ASC, scheduled_at ASC, created_at ASC").
			First(&task).Error

		if err != nil {
			return err 
		}

		if err := tx.Model(&task).Updates(map[string]interface{}{
			"status":     "processing",
			"updated_at": time.Now(),
		}).Error; err != nil {
			return err
		}
		return nil
	})

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil 
	}
	if err != nil {
		return nil, err
	}
	
	return &task, nil
}
