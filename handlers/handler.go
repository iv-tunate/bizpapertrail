package handlers

import (
	"log/slog"
	"net/http"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo"
)

type Handler struct {
	DB     *database.Queries
	Pool   *pgxpool.Pool
	Logger *slog.Logger
	Mailer *mailer.Mailer
}

func NEW(db *database.Queries, pool *pgxpool.Pool, logger *slog.Logger, mailer *mailer.Mailer) *Handler {
	return &Handler{DB: db, Pool: pool, Logger: logger, Mailer: mailer}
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
