package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime"

	"github.com/labstack/echo"
)

func RecoverMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		defer func() {
			if r := recover(); r != nil {
				buf := make([]byte, 4096)
				n := runtime.Stack(buf, false)

				fmt.Printf("\n--- PANIC RECOVERED ---\nError: %v\nMethod: %s\nPath: %s\n%s\n-----------------------\n",
					r, c.Request().Method, c.Request().URL.Path, string(buf[:n]))

				slog.Error("PANIC RECOVERED",
					"error", fmt.Sprintf("%v", r),
					"method", c.Request().Method,
					"path", c.Request().URL.Path,
				)
				c.JSON(http.StatusInternalServerError, map[string]string{
					"message": "An unexpected error occurred",
				})
			}
		}()
		return next(c)
	}
}
