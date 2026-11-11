package handler

import (
	"strconv"

	"github.com/Rodco-off/Birwi/internal/domain"
	"github.com/Rodco-off/Birwi/internal/repository"
	"github.com/Rodco-off/Birwi/utils/helpers"
	"github.com/labstack/echo"
)

type SearchHandler struct {
	repo repository.CompanyRepository
}

func NewSearchHandler(repo repository.CompanyRepository) *SearchHandler {
	return &SearchHandler{repo: repo}
}

func (handler *SearchHandler) SearchCompany(cont echo.Context) (*domain.Company, error) {
	query := cont.QueryParam("query")

	if check := helpers.IsValidUint(query); check {
		res, _ := strconv.ParseUint(query, 10, 64)
		company, err := handler.repo.GetByINN(uint(res))
		return company, err
	}

	company, err := handler.repo.GetByName(query)
	return company, err
}
