package routes

import (
	"echo-api/handlers"

	"github.com/labstack/echo/v4"
)

func Routes(e *echo.Echo) {
	users := e.Group("/v1")

	users.GET("/users", handlers.User)
}