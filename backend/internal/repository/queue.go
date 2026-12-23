package repository

import (
	"errors"
	"log"
	"time"

	"github.com/Rodco-off/Birwi/internal/checko"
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

func (r *QueueTaskRepository) TaskNotComplete(task *domain.QueueTask, err error) {
	if task.Status != "processing" || err == nil {
		return
	}
	rateLimitErr := &checko.RateLimitError{}
	if errors.As(err, &rateLimitErr) {
		log.Printf("The task with the ID: %d was stopped because the limit was reached.", task.ID)
		task.ScheduledAt = rateLimitErr.ResetAt
		task.Status = "pending"
		task.UpdatedAt = time.Now()
		msg := "Rate limit exceeded"
		task.LastError = &msg
		updateErr := r.Update(task)
		if updateErr != nil {
			log.Printf("Error updating task with ID %d: %v", task.ID, updateErr)
		}
		return
	}

	errString := err.Error()
	task.LastError = &errString
	now := time.Now()
	task.UpdatedAt = now

	if task.Attempts > 2 {
		task.CompletedAt = &now
		task.Status = "failed"
		log.Printf("The task with the ID: %d was assigned the status \"failed\" with error: %s", task.ID, errString)
	} else {
		task.Status = "pending"
		task.ScheduledAt = now.Add(5 * time.Minute)
		task.Attempts += 1
		log.Printf("The task with the ID: %d was assigned the status \"pending\" with error: %s", task.ID, errString)
	}
	updateErr := r.Update(task)
	if updateErr != nil {
		log.Printf("Error updating task with ID %d: %v", task.ID, updateErr)
	}
}
