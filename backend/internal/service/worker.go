package service

import (
	"encoding/json"
	"log"
	"time"

	"github.com/Rodco-off/Birwi/internal/checko"
	"github.com/Rodco-off/Birwi/internal/domain"
	"github.com/Rodco-off/Birwi/internal/repository"
)

const TIMESLEEPWORKER = 30

type ServiceWorker struct {
	QuequeRepo  *repository.QueueTaskRepository
	CompanyRepo *repository.CompanyRepository
	Checko      *checko.Client
}

func (ser *ServiceWorker) Worker() error {
	for {
		task, err := ser.QuequeRepo.TakeNext()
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
		switch task.Type {
		case "find_company":
			ser.ProcessFindCompany(task)
		case "fetch_company_full":
			log.Printf("Starting the fetch company full info with id work order %d", task.ID)
		case "fetch_report":
			log.Printf("Starting the fetch report with id work order %d", task.ID)
		case "fetch_company_activities":
			log.Printf("Starting the fetch company acivities with id work order %d", task.ID)
		case "fetch_company_metrics":
			log.Printf("Starting the fetch company metrics with id work order %d", task.ID)
		case "calculate_metrics":
			log.Printf("Starting the calculation of metrics with id work order %d", task.ID)
		case "refresh_reports":
			log.Printf("Starting the refresh of reports with id work order %d", task.ID)
		case "refresh_company":
			log.Printf("Starting the refresh of company with id work order %d", task.ID)
		case "refresh_activities":
			log.Printf("Starting the refresh of activities with id work order %d", task.ID)
		default:
			log.Printf("Unknown task type: %s and id: %d", task.Type, task.ID)
		}
	}
}

func (ser *ServiceWorker) ProcessFindCompany(task *domain.QueueTask) {
	log.Printf("Starting the search for the company with id work order %d", task.ID)
	var findCompanyPayload domain.FindCompanyPayload
	if err := json.Unmarshal(task.Payload, &findCompanyPayload); err != nil {
		log.Printf("Error unmarshalling find company payload: %v", err)
		ser.QuequeRepo.TaskNotComplete(task, err)
		return
	}

	data, err := ser.Checko.GetCompanyMinInfo(findCompanyPayload.CompanyName)
	if err != nil {
		log.Printf("Error fetching company min info: %v", err)
		ser.QuequeRepo.TaskNotComplete(task, err)
		return
	}

	var company domain.Company
	company.Name = &data.Name
	company.ShortName = &data.ShortName
	company.INN = &data.INN
	company.OGRN = &data.OGRN
	company.Status = &data.Status
	company.MoexEmitterID = &findCompanyPayload.EmitterID

	err = ser.CompanyRepo.Create(&company)
	if err != nil {
		log.Printf("Error creating company in database: %v", err)
		ser.QuequeRepo.TaskNotComplete(task, err)
		return
	}

	task.Status = "done"
	task.UpdatedAt = time.Now()

	if err := ser.QuequeRepo.Update(task); err != nil {
		log.Printf("Error updating task status: %v", err)
		return
	}
	log.Printf("Successfully processed find company task with id work order %d", task.ID)

	fetchCompanyFullPayload := domain.FetchCompanyFullPayload{
		CompanyID: company.ID,
		INN:       *company.INN,
	}
	payloadBytes, err := json.Marshal(fetchCompanyFullPayload)
	if err != nil {
		log.Printf("Error marshalling fetch company full payload: %v", err)
		return
	}

	newTask := &domain.QueueTask{
		Type:      "fetch_company_full",
		Payload:   payloadBytes,
		Status:    "pending",
		Attempts:  0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := ser.QuequeRepo.Create(newTask); err != nil {
		log.Printf("Error creating new task for fetch_company_full: %v", err)
		return
	}
	log.Printf("Successfully created new task for fetch_company_full with id work order %d", newTask.ID)
}
