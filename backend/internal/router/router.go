package router

import (
	"net/http"

	"github.com/Rodco-off/Birwi/internal/handler"
	"github.com/Rodco-off/Birwi/internal/middleware"
	"github.com/labstack/echo"
)

func NewRouter(companyHandl *handler.CompanyHandler) *echo.Echo {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.Session)

	api := e.Group("/api")
	{
		api.GET("/search", companyHandl.Search)
		api.GET("/get_info", companyHandl.GetInfo)
	}

	e.GET("/health", func(cont echo.Context) error {
		return cont.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	return e
}
