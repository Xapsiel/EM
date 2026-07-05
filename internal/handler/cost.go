package handler

import (
	"errors"
	"time"

	"effective-mobile/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CalculateTotalCost godoc
// @Summary      Подсчитать суммарную стоимость подписок
// @Description  Возвращает общую сумму трат пользователя на подписки за выбранный период месяцев
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query     string  true   "UUID пользователя"
// @Param        from          query     string  true   "Дата начала периода (MM-YYYY)"
// @Param        to            query     string  true   "Дата окончания периода (MM-YYYY)"
// @Param        service_name  query     string  false  "Фильтр по названию сервиса (опционально)"
// @Success      200           {object}  map[string]int64 "Результат расчета"
// @Failure      400           {object}  map[string]string "Отсутствующие параметры или неверный формат дат"
// @Failure      500           {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions/total-cost [get]
func (h *Handler) CalculateTotalCost(c *fiber.Ctx) error {
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "параметр user_id обязателен",
		})
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректный формат user_id",
		})
	}

	fromStr := c.Query("from")
	if fromStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "параметр from обязателен",
		})
	}
	from, err := time.Parse("01-2006", fromStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректный формат даты from, ожидается MM-YYYY",
		})
	}

	toStr := c.Query("to")
	if toStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "параметр to обязателен",
		})
	}
	to, err := time.Parse("01-2006", toStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректный формат даты to, ожидается MM-YYYY",
		})
	}

	var serviceName *string
	if name := c.Query("service_name"); name != "" {
		serviceName = &name
	}

	totalCost, err := h.service.CalculateTotalCost(c.UserContext(), userID, serviceName, from, to)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPeriod) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		h.logger.Error("не удалось подсчитать суммарную стоимость", "user_id", userID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "внутренняя ошибка сервера"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"total_price": totalCost,
	})
}
