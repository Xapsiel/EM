package handler

import (
	"log/slog"
	"time"

	_ "effective-mobile/docs"
	"effective-mobile/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
)

type Handler struct {
	service service.Service
	logger  *slog.Logger
}

func NewHandler(service service.Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) RegisterRoutes(app *fiber.App) {
	app.Use(recover.New())
	app.Use(h.loggerMiddleware)

	api := app.Group("/subscriptions")
	
	api.Post("/", h.CreateSubscription)
	api.Get("/", h.ListSubscriptions)
	api.Get("/total-cost", h.CalculateTotalCost)
	
	api.Get("/:id", h.GetSubscription)
	api.Put("/:id", h.UpdateSubscription)
	api.Delete("/:id", h.DeleteSubscription)

	app.Get("/swagger/*", swagger.HandlerDefault)
}

func (h *Handler) loggerMiddleware(c *fiber.Ctx) error {
	start := time.Now()

	err := c.Next()

	duration := time.Since(start)
	status := c.Response().StatusCode()

	h.logger.Info("запрос обработан",
		slog.String("method", c.Method()),
		slog.String("path", c.Path()),
		slog.String("query", string(c.Request().URI().QueryString())),
		slog.Int("status", status),
		slog.Duration("duration", duration),
		slog.String("ip", c.IP()),
	)

	return err
}
