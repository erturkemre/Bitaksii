package http

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func NewRouter(driverProxyHandler *DriverProxyHandler) *echo.Echo {
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Driver proxy routes
	drivers := e.Group("/drivers")
	{
		drivers.POST("", driverProxyHandler.CreateDriver)
		drivers.PUT("/:id", driverProxyHandler.UpdateDriver)
		drivers.GET("", driverProxyHandler.ListDrivers)
		drivers.GET("/nearby", driverProxyHandler.NearbyDrivers)
	}

	return e
}
