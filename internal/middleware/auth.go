package middleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/handlers"
	"github.com/iv-tunate/bizpapertrail/internal/auth"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

func JWTMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		token, err := utils.ExtractJwtFromHeader(c)
		if err != nil {
			slog.InfoContext(ctx, "Empty or missing header or header value", "Details", map[string]any{
				"Location": "JWTMiddleware",
			})
			return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or Expired Token", http.StatusText(http.StatusUnauthorized))
		}

		claims, jwtToken, err := auth.ValidateToken(token)
		if err != nil {
			slog.InfoContext(ctx, "Invalid or Expired Token", "Details", map[string]any{
				"claims": claims,
			})
			return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or Expired Token", http.StatusText(http.StatusUnauthorized))
		}

		cacheKey := fmt.Sprintf("Blacklist:%s", jwtToken.Signature)

		if cache.BlacklistedTokensCache.Has(cacheKey) {
			slog.ErrorContext(ctx, "An attempt to access a resource with revoked jwt token ", "Error Details", map[string]any{
				"Location": "JWTMiddleware",
			})
			return utils.ErrorResponse(c, http.StatusForbidden, "Revoked Authorization Token", http.StatusText(http.StatusForbidden))
		}

		if !claims.Verified {
			slog.InfoContext(ctx, "Attempt to access resource by unverified user", "claims:", claims)
			return utils.ErrorResponse(c, http.StatusForbidden, "User email unverified", http.StatusText(http.StatusForbidden))
		}

		if claims.Blacklisted {
			slog.InfoContext(ctx, "Attempt to access resource by blacklisted user", "claims:", claims)
			return utils.ErrorResponse(c, http.StatusForbidden, "Blacklisted user", http.StatusText(http.StatusForbidden))
		}
		c.Set(utils.UserIdKey, claims.UserID)
		c.Set(utils.UserRoleKey, claims.Role)

		return next(c)
	}
}

func AdminMiddleWare(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		role, ok := c.Get(utils.UserRoleKey).(string)
		if !ok || role != "Admin" {
			slog.InfoContext(c.Request().Context(), "Forbidden attempt to access admin resource by non admin user")
			return utils.ErrorResponse(c, http.StatusForbidden, "Forbidden Access", http.StatusText(http.StatusForbidden))
		}
		return next(c)
	}
}

func PremiumMiddleware(h *handlers.Handler) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()
			middleware := "PremiumMiddleware"

			userID, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
			if err != nil {
				slog.ErrorContext(
					ctx,
					"Error parsing user ID",
					"Error", err,
					"Location", middleware,
				)

				return utils.ErrorResponse(
					c,
					http.StatusBadRequest,
					"Invalid User ID",
					http.StatusText(http.StatusBadRequest),
				)
			}

			premiumType, err := h.DB.CheckPremiumType(ctx, userID)
			if err != nil {
				statusCode, msg := utils.ParseDbError(err)
				slog.ErrorContext(
					ctx,
					"Error fetching user premium type",
					"Error", err.Error(),
					"Message", msg,
					"StatusCode", statusCode,
					"Location", middleware,
				)

				return utils.ErrorResponse(
					c,
					http.StatusForbidden,
					"You are not authorized to access this resource",
					http.StatusText(http.StatusForbidden),
				)
			}

			if premiumType != "premium" && premiumType != "premium-pro" {
				slog.InfoContext(
					ctx,
					"Forbidden attempt to access premium resource by non-premium user",
					"Details",
					map[string]any{
						"Location":    middleware,
						"UserID":      userID,
						"PremiumType": premiumType,
					},
				)

				return utils.ErrorResponse(
					c,
					http.StatusForbidden,
					"Forbidden Access",
					http.StatusText(http.StatusForbidden),
				)
			}

			return next(c)
		}
	}
}

// func PremiumProMiddleware(next echo.HandlerFunc, h *handlers.Handler) echo.HandlerFunc {
// 	return func(c echo.Context) error {
// 		ctx := c.Request().Context()
// 		middleware := "PremiumProMiddleware"

// 		userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
// 		if err != nil {
// 			slog.ErrorContext(ctx, "Error parsing user ID", "Error", err, "Location", middleware)
// 			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid User ID", http.StatusText(http.StatusBadRequest))
// 		}
// 		premiumType, err := h.DB.CheckPremiumType(ctx, userId)
// 		if err != nil {
// 			slog.ErrorContext(ctx, "Error fetching user premium type", "Error", err, "Location", middleware)
// 			return utils.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", http.StatusText(http.StatusInternalServerError))
// 		}
// 		if premiumType != "premium-pro" {
// 			slog.InfoContext(ctx, "Forbidden attempt to access premium-pro resource by non-premium pro user")
// 			return utils.ErrorResponse(c, http.StatusForbidden, "Forbidden Access", http.StatusText(http.StatusForbidden))
// 		}
// 		return next(c)
// 	}
// }
