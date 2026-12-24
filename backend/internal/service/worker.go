package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Rodco-off/Birwi/internal/checko"
	"github.com/Rodco-off/Birwi/internal/domain"
	"github.com/Rodco-off/Birwi/internal/repository"
)

const TIMESLEEPWORKER = 30

type ServiceWorker struct {
	QueueRepo    *repository.QueueTaskRepository
	CompanyRepo  *repository.CompanyRepository
	SecurityRepo *repository.SecurityRepository
	Checko       *checko.Client
}

func (ser *ServiceWorker) Worker() error {
	for {
		task, err := ser.QueueRepo.TakeNext()
		if err != nil {
			log.Printf("Error taking next task: %v", err)
			time.Sleep(TIMESLEEPWORKER * time.Second)
			continue
		}
		if task == nil {
			log.Println("The worker has run out of tasks")
			time.Sleep(TIMESLEEPWORKER * time.Second)
			continue
		}

		log.Printf("Starting task %d of type %s", task.ID, task.Type)

		var procErr error
		switch task.Type {
		case "find_company":
			procErr = ser.ProcessFindCompany(task)
		case "fetch_company_full":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case "fetch_report":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case "fetch_company_activities":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case "fetch_company_metrics":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case "calculate_metrics":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case "refresh_reports":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case "refresh_company":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case "refresh_activities":
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		default:
			procErr = fmt.Errorf("unknown task type: %s", task.Type)
		}

		if procErr != nil {
			log.Printf("Task %d (%s) failed: %v", task.ID, task.Type, procErr)
			ser.QueueRepo.TaskNotComplete(task, procErr)
			continue
		}

		now := time.Now()
		task.Status = "done"
		task.CompletedAt = &now
		task.UpdatedAt = now
		if err := ser.QueueRepo.Update(task); err != nil {
			log.Printf("Error marking task %d as done: %v", task.ID, err)
		} else {
			log.Printf("Task %d (%s) completed", task.ID, task.Type)
		}
	}
}

func (ser *ServiceWorker) ProcessFindCompany(task *domain.QueueTask) error {
	var payload domain.FindCompanyPayload
	if err := json.Unmarshal(task.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshal find_company payload: %w", err)
	}

	data, err := ser.Checko.GetCompanyMinInfo(payload.CompanyName)
	if err != nil {
		return fmt.Errorf("checko get company min info (%s): %w", payload.CompanyName, err)
	}

	company := domain.Company{
		Name:          &data.Name,
		ShortName:     &data.ShortName,
		INN:           &data.INN,
		OGRN:          &data.OGRN,
		Status:        &data.Status,
		MoexEmitterID: &payload.EmitterID,
	}

	if err := ser.CompanyRepo.Upsert(&company); err != nil {
		return fmt.Errorf("upsert company (emitter_id=%d): %w", payload.EmitterID, err)
	}

	if err := ser.SecurityRepo.LinkToCompany(company.ID, payload.EmitterID); err != nil {
		return fmt.Errorf("link securities to company %d: %w", company.ID, err)
	}

	if company.INN == nil || *company.INN == "" {
		return errors.New("company INN is empty after checko search")
	}

	nextPayload, err := json.Marshal(domain.FetchCompanyFullPayload{
		CompanyID: company.ID,
		INN:       *company.INN,
	})
	if err != nil {
		return fmt.Errorf("marshal fetch_company_full payload: %w", err)
	}

	now := time.Now()
	nextTask := &domain.QueueTask{
		Type:        "fetch_company_full",
		Payload:     nextPayload,
		Status:      "pending",
		Attempts:    0,
		Priority:    1,
		ScheduledAt: now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := ser.QueueRepo.Create(nextTask); err != nil {
		return fmt.Errorf("create fetch_company_full task: %w", err)
	}

	log.Printf("Created fetch_company_full task %d for company %d", nextTask.ID, company.ID)
	return nil
}
