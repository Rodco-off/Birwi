package main

import (
	"log"
	"os"
	"os/signal"

	"github.com/Rodco-off/Birwi/internal/config"
	"github.com/Rodco-off/Birwi/internal/db"
	"github.com/Rodco-off/Birwi/internal/handler"
	"github.com/Rodco-off/Birwi/internal/repository"
	"github.com/Rodco-off/Birwi/internal/router"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}
	conn, err := db.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	companyRepo := repository.NewCompanyRepository(conn)
	//companyReportRepo := repository.NewCompanyReportRepository(conn)

	handlSearchCompany := handler.NewSearchHandler(*companyRepo)
	handlerGetCompany := handler.NewGetInfoCompanyHandler(*companyRepo)

	router := router.NewRouter(handlSearchCompany, handlerGetCompany)

	go func() {
		log.Printf("Starting server on port %s", cfg.ServerPort)
		if err := router.Start(":" + cfg.ServerPort); err != nil {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	defer close(quit)
	signal.Notify(quit, os.Interrupt)
	<-quit
}
