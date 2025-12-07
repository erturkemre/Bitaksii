package middleware

import (
	"github.com/labstack/echo/v4"
)

func RequestLogger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Echo().Logger.Infof("%s %s", c.Request().Method, c.Request().URL)
			return next(c)
		}
	}
}
