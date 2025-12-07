package http

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func NewRouter(handler *DriverHandler) *echo.Echo {
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Driver routes
	drivers := e.Group("/drivers")
	{
		drivers.GET("/nearby", handler.NearbyDrivers)
		drivers.POST("", handler.CreateDriver)
		drivers.GET("", handler.ListDrivers)
		drivers.PUT("/:id", handler.UpdateDriver)
	}

	return e
}
