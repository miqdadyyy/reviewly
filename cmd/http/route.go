package main

import (
	"github.com/gofiber/fiber/v3"

	"github.com/Aincrads/go-project-template/cmd/http/routes"
)

func InitializeRoutes(app *fiber.App) {
	h := InitHandler()

	h.ConfigureHttpUtility(app.Group("/utility"))

	exampleRouter := app.Group("/example")
	routes.InitExampleRouter(exampleRouter, h)
}
