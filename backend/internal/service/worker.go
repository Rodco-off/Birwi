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
	DBrepo *repository.QueueTaskRepository
	Checko *checko.Client
}

func (ser *ServiceWorker) Worker() error {
	for {
		task, err := ser.DBrepo.TakeNext()
		if err != nil {
			log.Printf("Error taking next task: %v", err)
			time.Sleep(TIMESLEEPWORKER * time.Second)
		}
		if task == nil {
			log.Println("The worker has run out of tasks")
			time.Sleep(TIMESLEEPWORKER * time.Second)
		}
		switch task.Type {
		case "find_company":
			log.Printf("Starting the search for the company with id work order %d", task.ID)
			var findCompanyPayload domain.FindCompanyPayload
			if err := json.Unmarshal(task.Payload, &findCompanyPayload); err != nil {
				log.Printf("Error unmarshalling find company payload: %v", err)
				continue
			}

			data, err := ser.Checko.GetCompanyMinInfo(findCompanyPayload.CompanyName)
			if err != nil {
				log.Printf("Error fetching company min info: %v", err)
				continue
			}

			var company domain.Company
			company.Name = &data.Name
			company.ShortName = &data.ShortName
			company.INN = &data.INN
			company.OGRN = &data.OGRN
			company.Status = &data.Status

			if err := ser.DBrepo.Update(task); err != nil {
				log.Printf("Error updating task status: %v", err)
				continue
			}
			log.Printf("Successfully processed find company task with id work order %d", task.ID)
			// Потом добавлю сюда код для того чтобы он дальше искал полную инфу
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
