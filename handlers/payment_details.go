package handlers

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo"
)

func(h *Handler) GetUserPaymentDetails(c echo.Context) error{
	ctx := c.Request().Context()
	handler := "GetUserPaymentDetails"

	createdAtStr := c.QueryParam("created_at")
	var createdAt time.Time
	if createdAtStr == "" {
		createdAt = time.Now()
	} else {
		parsedTime, err := time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			h.Logger.ErrorContext(ctx, "Invalid created_at format", "error", err, "Handler:", handler)
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid created_at format, expected RFC3339", nil)
		}
		createdAt = parsedTime
	}

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil{
		h.Logger.ErrorContext(ctx, "Empty or invalid user id param", "Details", map[string]any{
			"Location": handler,
			"error": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Empty or invalid user id param", nil)
	}
	userPaymentDetails, err := h.DB.GetPaymentDetailsByUserId(ctx, database.GetPaymentDetailsByUserIdParams{
		UserID: userId,
		CreatedAt: pgtype.Timestamptz{Time: createdAt, Valid: true},
	})
	if err != nil{
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to get user payment details", "Details", map[string]any{
			"Location": handler,
			"error": err,
			"msg": msg,
		})
		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	return utils.SuccessResponse(c, 200, "User payment details fetched successfully", userPaymentDetails, nil)
}

func(h *Handler) GetPaymentDetailsById(c echo.Context) error{
	handler := "GetPaymentDetailsById"
	ctx := c.Request().Context()

	paymentId, err := uuid.Parse(c.Param("payment_id"))
	if err != nil{
		h.Logger.ErrorContext(ctx, "Empty or invalid payment id param", "Details", map[string]any{
			"Location": handler,
			"error": err,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid payment id param", nil)
	}

	paymentDetails, err := h.DB.GetPaymentDetail(ctx, paymentId)
	if err != nil{
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to get payment details", "Details", map[string]any{
			"Location": handler,
			"error": err,
			"msg": msg,
		})
		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	return utils.SuccessResponse(c, 200, "Payment details fetched successfully", paymentDetails, nil)
}