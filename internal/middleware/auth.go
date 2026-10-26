package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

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
		c.Set(utils.ActorIdKey, claims.UserID)
		c.Set(utils.UserRoleKey, claims.Role)
		c.Set(utils.OwnerIdKey, claims.OwnerID)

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

func PremiumProMiddleware(h *handlers.Handler) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()
			middleware := "PremiumProMiddleware"

			userID, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
			if err != nil {
				slog.ErrorContext(ctx, "Error parsing user ID", "Error", err, "Location", middleware)
				return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid User ID", http.StatusText(http.StatusBadRequest))
			}

			premiumType, err := h.DB.CheckPremiumType(ctx, userID)
			if err != nil || premiumType != "premium-pro" {
				slog.InfoContext(ctx, "Forbidden attempt to access a Premium Pro resource", "Location", middleware, "UserID", userID)
				return utils.ErrorResponse(c, http.StatusForbidden, "This feature needs an active Premium Pro plan", http.StatusText(http.StatusForbidden))
			}

			return next(c)
		}
	}
}

// Managers are only allowed to access a limited set of routes.
// The rest are for the owner and admins only.
// Some are just read only for them... because it's really none of their business
var managerRoutes = map[string]bool{
	"POST /api/auth/refresh": true,
	"POST /api/auth/logout":  true,

	"GET /api/user/:id":                              true,
	"GET /api/user/policies/:id":                     true,
	"GET /api/user/logo/:business_id":                true,
	"GET /api/business/accounts":                     true,
	"GET /api/templates":                             true,
	"GET /api/business/account/:business_id":         true,
	"GET /api/business/custom-policies/:business_id": true,

	"GET /api/business/inventory/:business_id":          true,
	"GET /api/business/inventory/:business_id/:item_id": true,
	"POST /api/business/inventory/:business_id":         true,
	"PUT /api/business/inventory/:business_id":          true,
	"DELETE /api/business/inventory/:business_id":       true,

	"POST /api/invoice":                            true,
	"PUT /api/invoice/:id":                         true,
	"GET /api/invoice":                             true,
	"GET /api/invoice/archived":                    true,
	"GET /api/invoice/:id":                         true,
	"PUT /api/invoice/status/:id":                  true,
	"PUT /api/invoice/archive/:id":                 true,
	"PUT /api/invoice/unarchive/:id":               true,
	"POST /api/invoice/send-due-date-reminder/:id": true,

	"POST /api/receipt":              true,
	"PUT /api/receipt/:id":           true,
	"GET /api/receipt":               true,
	"GET /api/receipt/archived":      true,
	"GET /api/receipt/:id":           true,
	"PUT /api/receipt/archive/:id":   true,
	"PUT /api/receipt/unarchive/:id": true,
}

func ManagerMiddleware(h *handlers.Handler) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, _ := c.Get(utils.UserRoleKey).(string)
			if role != utils.RoleManager {
				return next(c)
			}

			ctx := c.Request().Context()
			location := "ManagerMiddleware"
			deny := func(code int, msg string) error {
				return utils.ErrorResponse(c, code, msg, http.StatusText(code))
			}

			managerID, err := uuid.Parse(c.Get(utils.ActorIdKey).(string))
			if err != nil {
				return deny(http.StatusUnauthorized, "Invalid or Expired Token")
			}
			tokenOwnerID, err := uuid.Parse(c.Get(utils.OwnerIdKey).(string))
			if err != nil {
				return deny(http.StatusUnauthorized, "Invalid or Expired Token")
			}

			session, err := h.DB.GetManagerSession(ctx, managerID)
			if err != nil {
				return deny(http.StatusUnauthorized, "Invalid or Expired Token")
			}

			if session.OwnerID != tokenOwnerID {
				slog.WarnContext(ctx, "Manager token owner mismatch", "Location", location, "ManagerID", managerID)
				return deny(http.StatusUnauthorized, "Invalid or Expired Token")
			}

			if !session.Verified || session.MustResetPassword {
				return deny(http.StatusForbidden, "Please reset your password to continue")
			}

			if !session.OwnerVerified || session.OwnerBlacklisted {
				return deny(http.StatusForbidden, "This team account is unavailable")
			}

			if session.OwnerSubType != "premium-pro" {
				return deny(http.StatusForbidden, "TEAM_ACCESS_SUSPENDED")
			}

			if !managerRoutes[c.Request().Method+" "+c.Path()] {
				slog.WarnContext(ctx, "Manager tried to reach a route that is not allowed",
					"Location", location, "ManagerID", managerID, "Route", c.Request().Method+" "+c.Path())
				return deny(http.StatusForbidden, "Only the account owner can do this")
			}

			businesses, err := h.DB.GetManagerBusinesses(ctx, managerID)
			if err != nil {
				slog.ErrorContext(ctx, "Failed to load manager businesses", "Error", err, "Location", location)
				return deny(http.StatusInternalServerError, "Internal Server Error")
			}
			allowed := make([]uuid.UUID, 0, len(businesses))
			for _, b := range businesses {
				allowed = append(allowed, b.ID)
			}
			c.Set(utils.ManagerBusinessesKey, allowed)

			for _, raw := range []string{c.Param("business_id"), c.QueryParam("business_id")} {
				if strings.TrimSpace(raw) == "" {
					continue
				}
				id, err := uuid.Parse(raw)
				if err != nil || !utils.ManagerCanAccessBusiness(c, id) {
					return deny(http.StatusForbidden, "You do not have access to this business")
				}
			}

			c.Set(utils.ActorNameKey, session.Name)
			c.Set(utils.UserIdKey, session.OwnerID.String())
			return next(c)
		}
	}
}
