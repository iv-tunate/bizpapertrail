package handlers

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/subscription"
	"github.com/labstack/echo"
)

func (h Handler) InitiateSubscriptionOnPaystack(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "InitiateSubscriptionOnPaystack"

	planCode := c.QueryParam("plan_code")
	if planCode == "" {
		h.Logger.InfoContext(ctx, "Empty or invalid plan_code param", "Details", map[string]any{
			"Location":  handler,
			"plan_code": planCode,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid plan_code param", nil)
	}

	type jsonBody struct {
		Price float64 `json:"price" validate:"required"`
	}

	var body jsonBody
	if err := c.Bind(&body); err != nil {
		h.Logger.ErrorContext(ctx, "Failed to bind request body", "Details", map[string]any{
			"Location": handler,
			"error":    err,
		})
		return utils.ErrorResponse(c, 400, "Invalid request body", nil)
	}

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Empty or invalid user id param", "Details", map[string]any{
			"Location": handler,
			"user_id":  userId,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid user id param", nil)
	}

	hasActiveSub, err := h.DB.HasActiveSubscription(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while checking if user has an active subscription", "Details", map[string]any{
			"Location": handler,
			"error":    err.Error(),
			"msg":      msg,
		})
		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	if hasActiveSub == true {
		h.Logger.InfoContext(ctx, "User with active subscription tried to subscribe again", "Details", map[string]any{
			"Location": handler,
			"user_id":  userId,
		})

		return utils.ErrorResponse(c, http.StatusConflict, "You have an active subscription already", http.StatusText(http.StatusConflict))
	}

	email, err := h.DB.GetUserEmail(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to get user email", "Details", map[string]any{
			"Location": handler,
			"error":    err,
			"msg":      msg,
		})
		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	plan, err := h.DB.GetPlanByCode(ctx, planCode)
	statusCode, msg := utils.ParseDbError(err)
	if err != nil {
		h.Logger.ErrorContext(ctx, "Failed to get plan by plancode", "Details", map[string]any{
			"Location":  handler,
			"error":     err,
			"plan_code": planCode,
			"msg":       msg,
		})
		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	var ngnPrice float64 = body.Price

	if plan.DurationMonths == 6 {
		ngnPrice = 27800
	} else if plan.DurationMonths == 4 || plan.DurationMonths == 3 {
		ngnPrice = 19500
	} else if plan.DurationMonths == 1 {
		ngnPrice = 4999
	}

	payload := &subscription.PaystackInitializationRequest{
		Email:    email,
		PlanCode: planCode,
		Amount:   int64(ngnPrice * 100),
		Metadata: map[string]any{
			"user_id":       userId,
			"plan_id":       plan.ID,
			"plan_name":     plan.PlanName,
			"plan_amount":   plan.Price,
			"plan_interval": plan.DurationMonths,
		},
	}

	res, err := h.Paystack.IntializePaystackSubscription(ctx, payload)
	if err != nil {
		h.Logger.ErrorContext(ctx, "Failed to initialize paystack subscription", "Details", map[string]any{
			"Location": handler,
			"error":    err,
		})
		return utils.ErrorResponse(c, 500, "An error occured", nil)
	}

	var amount pgtype.Numeric
	if err := amount.Scan(fmt.Sprintf("%.2f", ngnPrice)); err != nil {
		h.Logger.ErrorContext(ctx, "Failed to scan amount to pgtype.Numeric", "Details", map[string]any{
			"Location": handler,
			"error":    err,
		})
		return utils.ErrorResponse(c, 400, "Invalid price format", nil)
	}
	err = h.DB.AddPaymentDetail(ctx, database.AddPaymentDetailParams{
		UserID:          userId,
		AmountPaid:      amount,
		Currency:        "NGN",
		PaymentStatus:   "pending",
		ProviderOrderID: res.Data.Reference,
		Provider:        "PAYSTACK",
	})
	if err != nil {
		h.Logger.ErrorContext(ctx, "Failed to add payment detail", "Details", map[string]any{
			"Location": handler,
			"error":    err,
		})
		return utils.ErrorResponse(c, 500, "An error occured", nil)
	}

	h.Logger.InfoContext(ctx, "Successfully initialized paystack subscription", "Details", map[string]any{
		"Location":      handler,
		"user_id":       userId,
		"email":         email,
		"plan_id":       plan.ID,
		"plan_name":     plan.PlanName,
		"plan_amount":   plan.Price,
		"plan_interval": plan.DurationMonths,
	})

	return utils.SuccessResponse(c, 200, "Paystack subscription initialized successfully", res.Data.AuthorizationURL, nil)
}

func (h Handler) GetUserSubscription(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "GetUserSubscription"

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Empty or invalid user id param", "Details", map[string]any{
			"Location": handler,
			"user_id":  userId,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid user id param", nil)
	}

	subscription, err := h.DB.GetUserSubscription(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)

		if statusCode == 404 {
			msg = "No subscription found for this user"
			h.Logger.InfoContext(ctx, "No user subscription found", "Details", map[string]any{
				"Location": handler,
				"user_id":  userId,
			})
		} else {
			h.Logger.ErrorContext(ctx, "Failed to get user subscription", "Details", map[string]any{
				"Location": handler,
				"error":    err,
				"msg":      msg,
			})
		}

		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	return utils.SuccessResponse(c, 200, "User subscription retrieved successfully", subscription, nil)
}

func (h Handler) GetActiveSubscription(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "GetActiveSubscription"

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Empty or invalid user id param", "Details", map[string]any{
			"Location": handler,
			"user_id":  userId,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid user id param", nil)
	}

	subscription, err := h.DB.GetActiveUserSubscription(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)

		if statusCode == 404 {
			msg = "No active subscription found for this user"
			h.Logger.InfoContext(ctx, "No active user subscription found", "Details", map[string]any{
				"Location": handler,
				"user_id":  userId,
			})
		} else {
			h.Logger.ErrorContext(ctx, "Failed to get active user subscription", "Details", map[string]any{
				"Location": handler,
				"error":    err,
				"msg":      msg,
			})
		}

		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	return utils.SuccessResponse(c, 200, "Active user subscription retrieved successfully", subscription, nil)
}
