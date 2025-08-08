package stock

import (
	"gogag/data"
	"gogag/model"

	"github.com/gofiber/fiber/v2"
)

func GetAllData(c *fiber.Ctx) error {
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	return c.JSON(model.Latest)
}

func GetGear(c *fiber.Ctx) error {
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	return c.JSON(model.Latest.Gear)
}

func GetSeeds(c *fiber.Ctx) error {
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	return c.JSON(model.Latest.Seeds)
}

func GetCosmetics(c *fiber.Ctx) error {
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	return c.JSON(model.Latest.Cosmetics)
}

func GetEventShop(c *fiber.Ctx) error {
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	return c.JSON(model.Latest.Honey)
}

func GetEggs(c *fiber.Ctx) error {
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	return c.JSON(model.Latest.Eggs)
}

func GetWeather(c *fiber.Ctx) error {
	data.Mu.RLock()
	defer data.Mu.RUnlock()
	return c.JSON(model.Latest.Weather)
}
