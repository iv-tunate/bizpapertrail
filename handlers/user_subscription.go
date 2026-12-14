package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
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
		Price     float64 `json:"price" validate:"required"`
		AutoRenew bool    `json:"auto_renew"`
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

	if status, msg := h.checkCanSubscribe(c, userId, plan.SubType); status != 0 {
		return utils.ErrorResponse(c, status, msg, http.StatusText(status))
	}

	ngnPrice := body.Price
	if plan.NgnPrice.Valid {
		if v, err := plan.NgnPrice.Float64Value(); err == nil && v.Valid && v.Float64 > 0 {
			ngnPrice = v.Float64
		}
	}
	if ngnPrice <= 0 {
		return utils.ErrorResponse(c, 400, "This plan has no price set", nil)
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
			"sub_type":      plan.SubType,
			"auto_renew":    body.AutoRenew,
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
		"auto_renew":    body.AutoRenew,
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
				"error":    err.Error(),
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

func (h Handler) CancelSubscription(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "CancelSubscription"

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Empty or invalid user id param", "Details", map[string]any{
			"Location": handler,
			"user_id":  userId,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid user id param", nil)
	}

	sub, err := h.DB.GetActiveUserSubscription(ctx, userId)
	if err != nil {
		return utils.ErrorResponse(c, 404, "No active subscription found to cancel", nil)
	}

	if strings.ToUpper(sub.Provider) == "PAYSTACK" {
		if strings.HasPrefix(sub.ProviderSubID, "SUB_") {
			if err := h.Paystack.DisableSubscription(ctx, sub.ProviderSubID); err != nil {
				h.Logger.ErrorContext(ctx, "Failed to disable subscription at Paystack", "Details", map[string]any{
					"Location": handler,
					"sub_id":   sub.ProviderSubID,
					"error":    err,
				})
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Could not cancel your subscription with the payment provider. Please try again or contact support.", nil)
			}
		}
	} else if strings.ToUpper(sub.Provider) == "PADDLE" && h.Paddle != nil {
		if strings.HasPrefix(sub.ProviderSubID, "sub_") {
			if err := h.Paddle.CancelSubscription(ctx, sub.ProviderSubID); err != nil {
				h.Logger.ErrorContext(ctx, "Failed to cancel subscription at Paddle", "Details", map[string]any{
					"Location": handler,
					"sub_id":   sub.ProviderSubID,
					"error":    err,
				})
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Could not cancel your subscription with the payment provider. Please try again or contact support.", nil)
			}
		}
	}

	if err := h.DB.SetAutoRenew(ctx, database.SetAutoRenewParams{
		UserID:    userId,
		AutoRenew: false,
	}); err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to update auto_renew status", "Details", map[string]any{
			"Location": handler,
			"error":    err,
			"msg":      msg,
		})
		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	cache.UserDetailsCache.Delete(utils.UserDetailkey(userId.String()))

	return utils.SuccessResponse(c, 200, "Subscription renewal has been cancelled. You will continue to have access until the end of your current billing period.", nil, nil)
}
