package analytics

import (
	"klinik-pkp-api/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RecordVisitHandler(ctx *fiber.Ctx) error {
	var payload RecordVisitPayload
	if err := ctx.BodyParser(&payload); err != nil {
		return utils.JSONResponse(ctx, fiber.StatusBadRequest, "invalid payload", err, true)
	}

	ip := strings.TrimSpace(strings.Split(ctx.Get("X-Forwarded-For"), ",")[0])
	if ip == "" {
		ip = ctx.IP()
	}
	ua := ctx.Get("User-Agent")

	if err := h.service.RecordVisit(ctx.UserContext(), payload.Path, payload.Referrer, ip, ua); err != nil {
		return utils.JSONResponse(ctx, fiber.StatusInternalServerError, "failed to record visit", err, true)
	}

	return ctx.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) GetSummaryHandler(ctx *fiber.Ctx) error {
	days := ctx.QueryInt("days", 30)
	search := ctx.Query("search", "")

	summary, err := h.service.GetSummary(ctx.UserContext(), days, search)
	if err != nil {
		return utils.JSONResponse(ctx, fiber.StatusInternalServerError, "failed to load analytics summary", err, true)
	}

	return utils.JSONResponse(ctx, fiber.StatusOK, "success", summary, false)
}
