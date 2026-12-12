package service

import (
	"github.com/Rodco-off/Birwi/internal/moex"
	"github.com/Rodco-off/Birwi/internal/repository"
)

type ServiceSync struct {
	moex  *moex.Client
	repo  *repository.SecurityRepository
	queue *repository.QueueTaskRepository
}

func NewServiceSync(moex *moex.Client, repo *repository.SecurityRepository) *ServiceSync {
	return &ServiceSync{
		moex: moex,
		repo: repo,
	}
}
