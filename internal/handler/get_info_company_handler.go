package handler

import (
	"strconv"

	"github.com/Rodco-off/Birwi/internal/domain"
	"github.com/Rodco-off/Birwi/internal/repository"
	"github.com/labstack/echo"
)

type GetInfoCompanyHandler struct {
	repo repository.CompanyRepository
}

func NewGetInfoCompanyHandler(repo repository.CompanyRepository) *GetInfoCompanyHandler {
	return &GetInfoCompanyHandler{repo: repo}
}

func (handler *GetInfoCompanyHandler) GetInfoCompany(cont echo.Context) (*domain.Company, error) {
	query := cont.QueryParam("query")
	res, _ := strconv.ParseUint(query, 10, 64)
	company, err := handler.repo.GetByINN(uint(res))
	return company, err
}
