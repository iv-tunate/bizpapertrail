package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

func checkServerStatus(ctx echo.Context) error {
	slog.Info("Health check endpoint hit",
		"ip", ctx.RealIP(),
		"user_agent", ctx.Request().UserAgent(),
		"time", time.Now().Format(time.RFC3339),
	)

	return utils.SuccessResponse(ctx, http.StatusOK, "Server running smoothly", "ok", nil)
}