package handler

import (
	"errors"
	"strings"

	"effective-mobile/internal/model"
	"effective-mobile/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CreateSubscription godoc
// @Summary      Создать новую запись о подписке
// @Description  Создает запись о подписке пользователя с указанием стоимости, даты начала и опциональной даты окончания
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        payload  body      model.SubscriptionPayload  true  "Данные для создания подписки"
// @Success      201      {object}  model.Subscription
// @Failure      400      {object}  map[string]string "Некорректный формат запроса или ошибка валидации"
// @Failure      500      {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions [post]
func (h *Handler) CreateSubscription(c *fiber.Ctx) error {
	var payload model.SubscriptionPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректное тело запроса: " + err.Error(),
		})
	}

	sub, err := h.service.CreateSubscription(c.UserContext(), payload)
	if err != nil {
		if strings.Contains(err.Error(), "обязательн") || strings.Contains(err.Error(), "формат") || strings.Contains(err.Error(), "не может") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		h.logger.Error("не удалось создать подписку", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "внутренняя ошибка сервера"})
	}

	return c.Status(fiber.StatusCreated).JSON(sub)
}

// GetSubscription godoc
// @Summary      Получить информацию о подписке по ID
// @Description  Возвращает данные о подписке по ее уникальному идентификатору (UUID)
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "UUID подписки"
// @Success      200  {object}  model.Subscription
// @Failure      400  {object}  map[string]string "Неверный формат UUID"
// @Failure      404  {object}  map[string]string "Подписка не найдена"
// @Failure      500  {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions/{id} [get]
func (h *Handler) GetSubscription(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректный формат идентификатора подписки",
		})
	}

	sub, err := h.service.GetSubscriptionByID(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "подписка не найдена"})
		}
		h.logger.Error("не удалось получить подписку", "id", id, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "внутренняя ошибка сервера"})
	}

	return c.Status(fiber.StatusOK).JSON(sub)
}

// UpdateSubscription godoc
// @Summary      Обновить существующую подписку по ID
// @Description  Обновляет все поля подписки новыми данными по ее UUID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id       path      string                     true  "UUID подписки"
// @Param        payload  body      model.SubscriptionPayload  true  "Данные для обновления подписки"
// @Success      200      {object}  model.Subscription
// @Failure      400      {object}  map[string]string "Некорректный формат запроса или ошибка валидации"
// @Failure      404      {object}  map[string]string "Подписка не найдена"
// @Failure      500      {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions/{id} [put]
func (h *Handler) UpdateSubscription(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректный формат идентификатора подписки",
		})
	}

	var payload model.SubscriptionPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректное тело запроса: " + err.Error(),
		})
	}

	sub, err := h.service.UpdateSubscription(c.UserContext(), id, payload)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "подписка не найдена"})
		}
		if strings.Contains(err.Error(), "обязательн") || strings.Contains(err.Error(), "формат") || strings.Contains(err.Error(), "не может") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		h.logger.Error("не удалось обновить подписку", "id", id, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "внутренняя ошибка сервера"})
	}

	return c.Status(fiber.StatusOK).JSON(sub)
}

// DeleteSubscription godoc
// @Summary      Удалить подписку по ID
// @Description  Удаляет запись о подписке из базы данных по ее UUID
// @Tags         subscriptions
// @Param        id   path      string  true  "UUID подписки"
// @Success      204  "Подписка успешно удалена (нет содержимого)"
// @Failure      400  {object}  map[string]string "Неверный формат UUID"
// @Failure      404  {object}  map[string]string "Подписка не найдена"
// @Failure      500  {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions/{id} [delete]
func (h *Handler) DeleteSubscription(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "некорректный формат идентификатора подписки",
		})
	}

	err = h.service.DeleteSubscription(c.UserContext(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "подписка не найдена"})
		}
		h.logger.Error("не удалось удалить подписку", "id", id, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "внутренняя ошибка сервера"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ListSubscriptions godoc
// @Summary      Получить список подписок
// @Description  Возвращает список всех подписок с опциональной фильтрацией по ID пользователя
// @Tags         subscriptions
// @Produce      json
// @Param        user_id  query     string  false  "Фильтр по UUID пользователя"
// @Success      200      {array}   model.Subscription
// @Failure      400      {object}  map[string]string "Неверный формат UUID пользователя"
// @Failure      500      {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions [get]
func (h *Handler) ListSubscriptions(c *fiber.Ctx) error {
	var userID *uuid.UUID
	if userIDStr := c.Query("user_id"); userIDStr != "" {
		parsed, err := uuid.Parse(userIDStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "некорректный формат user_id",
			})
		}
		userID = &parsed
	}

	subs, err := h.service.ListSubscriptions(c.UserContext(), userID)
	if err != nil {
		h.logger.Error("не удалось получить список подписок", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "внутренняя ошибка сервера"})
	}

	if subs == nil {
		subs = []model.Subscription{}
	}

	return c.Status(fiber.StatusOK).JSON(subs)
}
