package router

import (
	"github.com/Rodco-off/Birwi/internal/handler"
	"github.com/Rodco-off/Birwi/internal/middleware"
	"github.com/labstack/echo"
)

func NewRouter(handlSearchCompany *handler.SearchCompanyHandler, handlerGetCompany *handler.GetInfoCompanyHandler) *echo.Echo {
	e := echo.New()

	e.Use(middleware.LoggerMiddleware())
	e.Use(middleware.RecoverMiddleware())
	e.Use(middleware.SessionMiddleware)

	api := e.Group("/api")
	{
		api.GET("/search", handlSearchCompany.SearchCompany)
		api.GET("/get_info", handlerGetCompany.GetInfoCompany)
	}

	return e
}
