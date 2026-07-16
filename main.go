package main

import (
	"echo-api/routes"
	"github.com/labstack/echo/v4"
	"echo-api/db"
)

func main() {
	e := echo.New()
	db.DbConnect()
	db.MigrateDB()

	routes.Routes(e)

	e.Logger.Fatal(e.Start(":8080"))
}