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
	"github.com/Rodco-off/Birwi/utils/helpers"
)

const TIMESLEEPWORKER = 30

const FIND_COMPANY_TASK_TYPE = "find_company"
const FETCH_COMPANY_FULL_TASK_TYPE = "fetch_company_full"
const FETCH_COMPANY_REPORTS_TASK_TYPE = "fetch_company_reports"
const FETCH_COMPANY_ACTIVITIES_TASK_TYPE = "fetch_company_activities"
const FETCH_COMPANY_METRICS_TASK_TYPE = "fetch_company_metrics"
const CALCULATE_METRICS_TASK_TYPE = "calculate_metrics"
const REFRESH_REPORTS_TASK_TYPE = "refresh_reports"
const REFRESH_COMPANY_TASK_TYPE = "refresh_company"
const REFRESH_ACTIVITIES_TASK_TYPE = "refresh_activities"

const STATUS_PENDING = "pending"
const STATUS_DONE = "done"
const STATUS_FAILED = "failed"
const STATUS_PROCESSING = "processing"

type ServiceWorker struct {
	QueueRepo           *repository.QueueTaskRepository
	CompanyRepo         *repository.CompanyRepository
	CompanyActivityRepo *repository.CompanyActivityRepository
	SecurityRepo        *repository.SecurityRepository
	Checko              *checko.Client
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
		case FIND_COMPANY_TASK_TYPE:
			procErr = ser.processFindCompany(task)
		case FETCH_COMPANY_FULL_TASK_TYPE:
			procErr = ser.processFetchCompany(task)
		case FETCH_COMPANY_REPORTS_TASK_TYPE:
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case FETCH_COMPANY_ACTIVITIES_TASK_TYPE:
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case FETCH_COMPANY_METRICS_TASK_TYPE:
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case CALCULATE_METRICS_TASK_TYPE:
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case REFRESH_REPORTS_TASK_TYPE:
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case REFRESH_COMPANY_TASK_TYPE:
			procErr = fmt.Errorf("handler for task type %s is not implemented", task.Type)
		case REFRESH_ACTIVITIES_TASK_TYPE:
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
		task.Status = STATUS_DONE
		task.CompletedAt = &now
		task.UpdatedAt = now
		if err := ser.QueueRepo.Update(task); err != nil {
			log.Printf("Error marking task %d as done: %v", task.ID, err)
		} else {
			log.Printf("Task %d (%s) completed", task.ID, task.Type)
		}
	}
}

func (ser *ServiceWorker) processFindCompany(task *domain.QueueTask) error {
	var payload domain.FindCompanyPayload
	if err := json.Unmarshal(task.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshal find_company payload: %w", err)
	}

	data, err := ser.Checko.GetCompanyMinInfo(payload.CompanyName)
	if err != nil {
		return fmt.Errorf("checko get company min info (%s): %w", payload.CompanyName, err)
	}

	registrationDate, err := helpers.GetRegistrationDateFromString(data.RegistrationDate)
	if err != nil {
		log.Printf("Warning: failed to parse registration date for company emiter %d (inn=%s): %v", payload.EmitterID, data.INN, err)
	}

	company := domain.Company{
		Name:             &data.Name,
		ShortName:        &data.ShortName,
		INN:              helpers.StringPtrORNil(data.INN),
		OGRN:             helpers.StringPtrORNil(data.OGRN),
		KPP:              helpers.StringPtrORNil(data.KPP),
		Status:           &data.Status,
		MoexEmitterID:    &payload.EmitterID,
		RegistrationDate: registrationDate,
		Address:          &data.RegistrationAddress,
	}

	if company.INN == nil || *company.INN == "" {
		return errors.New("company INN is empty after checko search")
	}

	if err := ser.CompanyRepo.Upsert(&company); err != nil {
		return fmt.Errorf("upsert company (emitter_id=%d): %w", payload.EmitterID, err)
	}

	if err := ser.SecurityRepo.LinkToCompany(company.ID, payload.EmitterID); err != nil {
		return fmt.Errorf("link securities to company %d: %w", company.ID, err)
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
		Type:        FETCH_COMPANY_FULL_TASK_TYPE,
		Payload:     nextPayload,
		Status:      STATUS_PENDING,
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

func (ser *ServiceWorker) processFetchCompany(task *domain.QueueTask) error {
	var payload domain.FetchCompanyFullPayload
	if err := json.Unmarshal(task.Payload, &payload); err != nil {
		return fmt.Errorf("Unmarshal fetch_company_full payload: %w", err)
	}
	data, err := ser.Checko.GetCompanyFullInfo(payload.INN)
	if err != nil {
		return fmt.Errorf("Checko get company full info (%s): %w", payload.INN, err)
	}

	company := domain.Company{
		ID:                payload.CompanyID,
		Website:           &data.Contact.Website,
		Phone:             data.Contact.Phone,
		Email:             data.Contact.Email,
		RegionCode:        &data.Region.Code,
		RegionName:        &data.Region.Name,
		OKOPFCode:         &data.OKOPF.Code,
		OKOPFName:         &data.OKOPF.Name,
		IsSanctioned:      &data.IsSanctioned,
		IsIllegalFinance:  &data.IsIllegalFinance,
		HasDisqualified:   &data.HasDisqualified,
		HasMassManagement: &data.HasMassManagement,
		HasMassFounders:   &data.HasMassFounders,
	}

	if err := ser.CompanyRepo.Update(&company); err != nil {
		return fmt.Errorf("Update company (inn=%s): %w", payload.INN, err)
	}
	log.Printf("Company %d updated with full info", payload.CompanyID)

	now := time.Now()
	nextPayload, err := json.Marshal(domain.FetchCompanyReportsPayload{
		CompanyID: company.ID,
		INN:       payload.INN,
	})
	if err != nil {
		return fmt.Errorf("Marshal fetch_company_full payload: %w", err)
	}
	nextTask := &domain.QueueTask{
		Type:        FETCH_COMPANY_REPORTS_TASK_TYPE,
		Payload:     nextPayload,
		Status:      STATUS_PENDING,
		Attempts:    0,
		Priority:    1,
		ScheduledAt: now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := ser.QueueRepo.Create(nextTask); err != nil {
		return fmt.Errorf("Create fetch_company_reports task: %w", err)
	}

	log.Printf("Created fetch_company_reports task %d for company %d", nextTask.ID, company.ID)
	return nil
}

func (ser *ServiceWorker) processFetchCompanyActivities(okved map[string]string, secondaryOkved []map[string]string) error {
	companyMainActivity, err := createCompanyActivity(okved)
	if err != nil {
		log.Printf("Create company main activity: %s", err)
		return nil
	}

	if err := ser.CompanyActivityRepo.Create(&companyMainActivity); err != nil {
		return fmt.Errorf("Create company main activity: %w", err)
	}
	if len(secondaryOkved) == 0 {
		log.Printf("No secondary OKVED found")
		return nil
	}

	for _, secOkved := range secondaryOkved {
		companySecondaryActivity, err := createCompanyActivity(secOkved)
		if err != nil {
			log.Printf("Create company secondary activity: %s", err)
			continue
		}
		if err := ser.CompanyActivityRepo.Create(&companySecondaryActivity); err != nil {
			log.Printf("Create company secondary activity: %s", err)
			continue
		}
		// task := &domain.QueueTask{
		// 	Type:        FETCH_COMPANY_ACTIVITIES_TASK_TYPE,
		// 	Payload:     nil,
		// 	Status:      STATUS_PENDING,
		// 	Attempts:    0,
		// 	Priority:    1,
		// 	ScheduledAt: time.Now(),
		// 	CreatedAt:   time.Now(),
		// 	UpdatedAt:   time.Now(),
		// }
	}

	return nil
}

func createCompanyActivity(okved map[string]string) (domain.CompanyActivity, error) {
	if okved == nil {
		return domain.CompanyActivity{}, errors.New("okved map is nil")
	}

	code := okved["Code"]
	name := okved["Name"]
	companyActivity := domain.CompanyActivity{
		OkvedCode: &code,
		OkvedName: &name,
		IsPrimary: false,
	}

	return companyActivity, nil
}
