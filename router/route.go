package router

import (
	"github.com/gofiber/fiber/v2"
	"gogag/handler/stock"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/alldata", stock.GetAllData)
	api.Get("/gear", stock.GetGear)
	api.Get("/seeds", stock.GetSeeds)
	api.Get("/cosmetics", stock.GetCosmetics)
	api.Get("/eventshop", stock.GetEventShop)
	api.Get("/eggs", stock.GetEggs)
	api.Get("/weather", stock.GetWeather)

}
