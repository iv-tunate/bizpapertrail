package handlers

import (
	"github.com/google/uuid"

	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/subscription"
	"github.com/labstack/echo"
)

func (h Handler) InitiateSubscriptionOnPaystack(c echo.Context) error{
	ctx := c.Request().Context()
	handler := "InitiateSubscriptionOnPaystack"

	planCode := c.QueryParam("plan_code")
	if planCode == ""{
		h.Logger.InfoContext(ctx, "Empty or invalid plan_code param", "Details", map[string]any{
			"Location": handler,
			"plan_code": planCode,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid plan_code param", nil)
	}

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil{
		h.Logger.InfoContext(ctx, "Empty or invalid user id param", "Details", map[string]any{
			"Location": handler,
			"user_id": userId,
		})
		return utils.ErrorResponse(c, 400, "Empty or invalid user id param", nil)
	}

	email, err := h.DB.GetUserEmail(ctx, userId)
	if err != nil{
		h.Logger.ErrorContext(ctx, "Failed to get user email", "Details", map[string]any{
			"Location": handler,
			"error": err,
		})
		return utils.ErrorResponse(c, 500, "An error occured while fetching user email", nil)
	}

	plan, err := h.DB.GetPlanByCode(ctx, planCode)
	if err != nil{
		h.Logger.ErrorContext(ctx, "Failed to get plan by plancode", "Details", map[string]any{
			"Location": handler,
			"error": err,
		})
		return utils.ErrorResponse(c, 500, "An error occured while fetching the plan", nil)
	}

	payload := &subscription.PaystackInitializationRequest{
		Email: email,
		PlanCode: planCode,
		Metadata: map[string]any{
			"user_id": userId,
			"plan_id": plan.ID,
			"plan_name": plan.PlanName,
			"plan_amount": plan.Price,
			"plan_interval": plan.DurationMonths,
		},
	}

	res, err := h.Paystack.IntializePaystackSubscription(ctx, payload)
	if err != nil{
		h.Logger.ErrorContext(ctx, "Failed to initialize paystack subscription", "Details", map[string]any{
			"Location": handler,
			"error": err,
		})
		return utils.ErrorResponse(c, 500, "An error occured while initializing paystack subscription", nil)
	}

	h.Logger.InfoContext(ctx, "Successfully initialized paystack subscription", "Details", map[string]any{
		"Location": handler,
		"user_id": userId,
		"email": email,
		"plan_id": plan.ID,
		"plan_name": plan.PlanName,
		"plan_amount": plan.Price,
		"plan_interval": plan.DurationMonths,
	})

	return utils.SuccessResponse(c, 200, "Paystack subscription initialized successfully", res.Data.AuthorizationURL, nil)
}