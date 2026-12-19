package service

import (
	"log"
	"time"

	"github.com/Rodco-off/Birwi/internal/repository"
)

const TIMESLEEPWORKER = 30

type ServiceWorker struct {
	DBrepo *repository.QueueTaskRepository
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
			log.Printf("starting the search for the company with id work order %d", task.ID)
		case "fetch_report":
			log.Printf("starting the fetch report with id work order %d", task.ID)
		case "fetch_company_activities":
			log.Printf("starting the fetch company acivities with id work order %d", task.ID)
		case "fetch_company_metrics":
			log.Printf("starting the fetch company metrics with id work order %d", task.ID)
		case "calculate_metrics":
			log.Printf("starting the calculation of metrics with id work order %d", task.ID)
		case "refresh_reports":
			log.Printf("starting the refresh of reports with id work order %d", task.ID)
		case "refresh_company":
			log.Printf("starting the refresh of company with id work order %d", task.ID)
		case "refresh_activities":
			log.Printf("starting the refresh of activities with id work order %d", task.ID)
		default:
			log.Printf("Unknown task type: %s and id: %d", task.Type, task.ID)
			task.Status = "failed"
		}
	}
}
