package handlers

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
	"github.com/iv-tunate/bizpapertrail/internal/utils/paddle"
	"github.com/iv-tunate/bizpapertrail/internal/utils/subscription"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo"
)

type Handler struct {
	DB       *database.Queries
	Pool     *pgxpool.Pool
	Logger   *slog.Logger
	Mailer   *mailer.Mailer
	Paystack *subscription.PaystackService
	Paddle   *paddle.Service
}

func NEW(db *database.Queries, pool *pgxpool.Pool, logger *slog.Logger, mailer *mailer.Mailer, paystack *subscription.PaystackService, paddleService *paddle.Service) *Handler {
	return &Handler{DB: db, Pool: pool, Logger: logger, Mailer: mailer, Paystack: paystack, Paddle: paddleService}
}

func BindAndValidate[T any](c echo.Context, target *T) error {
	if err := c.Bind(target); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid JSON payload")
	}
	if errMap := utils.ValidateParams(*target); errMap != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, errMap)
	}
	return nil
}

func (h *Handler) CheckServerStatus(ctx echo.Context) error {
	dbCtx, cancel := context.WithTimeout(ctx.Request().Context(), 3*time.Second)
	defer cancel()
	err := h.Pool.Ping(dbCtx)

	if err != nil {
		slog.Error("Health check failed: Database is unreachable",
			"error", err,
			"ip", ctx.RealIP(),
		)
		return utils.ErrorResponse(ctx, http.StatusServiceUnavailable, "Database connection failure", nil)
	}

	slog.Info("Health check endpoint hit... Database ping successful",
		"ip", ctx.RealIP(),
		"user_agent", ctx.Request().UserAgent(),
		"time", time.Now().Format(time.RFC3339),
	)

	return utils.SuccessResponse(ctx, http.StatusOK, "Server running smoothly", "ok", nil)
}
