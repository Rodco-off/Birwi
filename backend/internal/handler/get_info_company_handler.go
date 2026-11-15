package handler

import (
	"net/http"
	"strconv"

	"github.com/Rodco-off/Birwi/internal/repository"
	"github.com/labstack/echo"
)

type GetInfoCompanyHandler struct {
	repo repository.CompanyRepository
}

func NewGetInfoCompanyHandler(repo repository.CompanyRepository) *GetInfoCompanyHandler {
	return &GetInfoCompanyHandler{repo: repo}
}

func (handler *GetInfoCompanyHandler) GetInfoCompany(cont echo.Context) error {
	query := cont.QueryParam("query")
	res, _ := strconv.ParseFloat(query, 64)
	company, err := handler.repo.GetByINN(uint(res))
	if err != nil {
		return cont.JSON(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	return cont.JSON(http.StatusOK, company)
}
