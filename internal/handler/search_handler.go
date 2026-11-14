package handler

import (
	"net/http"
	"strconv"

	"github.com/Rodco-off/Birwi/internal/repository"
	"github.com/Rodco-off/Birwi/utils/helpers"
	"github.com/labstack/echo"
)

type SearchCompanyHandler struct {
	repo repository.CompanyRepository
}

func NewSearchHandler(repo repository.CompanyRepository) *SearchCompanyHandler {
	return &SearchCompanyHandler{repo: repo}
}

func (handler *SearchCompanyHandler) SearchCompany(cont echo.Context) error {
	query := cont.QueryParam("query")

	if check := helpers.IsNumeric(query); check {
		res, _ := strconv.ParseFloat(query, 64)
		company, err := handler.repo.GetByINN(uint(res))
		if err != nil {
			return cont.JSON(http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
		return cont.JSON(http.StatusOK, company)
	}

	company, err := handler.repo.GetByName(query)
	if err != nil {
		return cont.JSON(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}
	return cont.JSON(http.StatusOK, company)
}
