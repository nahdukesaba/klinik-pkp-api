package analytics

import (
	"klinik-pkp-api/utils"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app fiber.Router, handler *Handler) {
	app.Post("/analytics/visit", handler.RecordVisitHandler)
	app.Get("/analytics/summary", utils.AuthMiddleware(handler.service.db), utils.RoleMiddleware("admin"), handler.GetSummaryHandler)
}
