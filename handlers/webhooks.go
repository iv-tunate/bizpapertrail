package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/models"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo"
)

func (h *Handler) PaystackSubscriptionWebhookHandler(c echo.Context) error {
	handler := "PaystackSubscriptionWebhookHandler"
	ctx := c.Request().Context()

	signature := c.Request().Header.Get("x-paystack-signature")
	if signature == "" {
		h.Logger.ErrorContext(ctx, "Empty paystack header signature", "Details", map[string]any{
			"handler": handler,
			"ip":      utils.ClientIP(c),
			"url":     c.Path(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack header signature", nil)
	}

	body := c.Request().Body
	defer body.Close()
	rawBody, err := io.ReadAll(body)
	if err != nil {
		h.Logger.ErrorContext(ctx, "Failed to read paystack request body", "Details", map[string]any{
			"handler": handler,
			"ip":      utils.ClientIP(c),
			"url":     c.Path(),
			"error":   err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Failed to read paystack request body", nil)
	}

	if ok := h.Paystack.VerifyPaystackSignature(rawBody, signature); !ok {
		h.Logger.ErrorContext(ctx, "Invalid paystack request signature", "Details", map[string]any{
			"handler": handler,
			"ip":      utils.ClientIP(c),
			"url":     c.Path(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid paystack request signature", nil)
	}

	var payload models.PaystackWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		h.Logger.ErrorContext(ctx, "Failed to unmarshal webhook payload", "Details", map[string]any{
			"handler": handler,
			"error":   err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook payload", nil)
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		h.Logger.ErrorContext(ctx, "Failed to begin transaction", "Details", map[string]any{
			"handler": handler,
			"error":   err,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
	}
	defer tx.Rollback(ctx)
	qtx := h.DB.WithTx(tx)

	var invalidatedUserID uuid.UUID
	var supersededSubs []database.SupersedePremiumSubscriptionsRow

	switch payload.Event {
	case "charge.success":
		h.Logger.InfoContext(ctx, "Received charge success event from paystack", "Details", map[string]any{
			"handler": handler,
			"payload": payload,
		})

		userIDRaw, ok := payload.Data.Metadata["user_id"].(string)
		if !ok {
			h.Logger.ErrorContext(ctx, "Missing or invalid user_id in paystack metadata", "Details", map[string]any{
				"handler":  handler,
				"metadata": payload.Data.Metadata,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook metadata", nil)
		}
		user_id, err := uuid.Parse(userIDRaw)
		if err != nil {
			h.Logger.ErrorContext(ctx, "Failed to parse user id from paystack metadata", "Details", map[string]any{
				"handler": handler,
				"error":   err,
				"user_id": userIDRaw,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook metadata", nil)
		}
		invalidatedUserID = user_id

		planIDRaw, ok := payload.Data.Metadata["plan_id"].(string)
		if !ok {
			h.Logger.ErrorContext(ctx, "Missing or invalid plan_id in paystack metadata", "Details", map[string]any{
				"handler": handler,
				"user_id": user_id,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook metadata", nil)
		}
		var pgUUID pgtype.UUID
		if err := pgUUID.Scan(planIDRaw); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to parse plan id from paystack metadata", "Details", map[string]any{
				"handler": handler,
				"error":   err,
				"user_id": user_id,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook metadata", nil)
		}

		planName, ok := payload.Data.Metadata["plan_name"].(string)
		if !ok {
			h.Logger.ErrorContext(ctx, "Missing or invalid plan_name in paystack metadata", "Details", map[string]any{
				"handler": handler,
				"user_id": user_id,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook metadata", nil)
		}

		var periodEnd pgtype.Timestamptz
		if payload.Data.NextPaymentDate != "" {
			if err := periodEnd.Scan(payload.Data.NextPaymentDate); err != nil {
				h.Logger.ErrorContext(ctx, "Failed to parse next payment date", "Details", map[string]any{
					"handler": handler,
					"error":   err,
					"user_id": user_id,
				})
				return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook payload", nil)
			}
		} else {
			var interval int
			if intervalStr, ok := payload.Data.Metadata["plan_interval"].(string); ok {
				interval, _ = strconv.Atoi(intervalStr)
			} else if intervalFloat, ok := payload.Data.Metadata["plan_interval"].(float64); ok {
				interval = int(intervalFloat)
			}

			if interval <= 0 {
				h.Logger.ErrorContext(ctx, "Missing or invalid plan_interval in paystack metadata", "Details", map[string]any{
					"handler":  handler,
					"user_id":  user_id,
					"metadata": payload.Data.Metadata,
				})
				return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook metadata", nil)
			}

			periodEnd = pgtype.Timestamptz{
				Time:  time.Now().AddDate(0, interval, 0),
				Valid: true,
			}
		}

		providerSubID := payload.Data.SubscriptionCode
		if providerSubID == "" {
			providerSubID = payload.Data.Reference
		}
		if providerSubID == "" {
			providerSubID = uuid.New().String()
		}

		plan, err := qtx.GetPlan(ctx, uuid.UUID(pgUUID.Bytes))
		if err != nil {
			h.Logger.ErrorContext(ctx, "Failed to load plan for paystack webhook", "Details", map[string]any{
				"handler": handler,
				"error":   err,
				"user_id": user_id,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		userSubscription, err := qtx.CreateUserSubscription(ctx, database.CreateUserSubscriptionParams{
			UserID:        user_id,
			PlanID:        pgUUID,
			ProviderSubID: providerSubID,
			Status:        "active",
			Provider:      "PAYSTACK",
			PlanName:      planName,
			PeriodEnd:     periodEnd,
			SubType:       plan.SubType,
		})
		if err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to create user subscription", "Details", map[string]any{
				"handler":    handler,
				"error":      err,
				"msg":        msg,
				"statusCode": statusCode,
				"user_id":    user_id,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		var amount pgtype.Numeric
		if err := amount.Scan(fmt.Sprintf("%.2f", float64(payload.Data.Amount)/100.0)); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to parse transaction amount", "Details", map[string]any{
				"handler": handler,
				"error":   err,
				"user_id": user_id,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook payload", nil)
		}

		subscriptionId := pgtype.UUID{
			Bytes: userSubscription.ID,
			Valid: true,
		}

		if err := qtx.AddPaymentDetail(ctx, database.AddPaymentDetailParams{
			UserID:          user_id,
			AmountPaid:      amount,
			Currency:        payload.Data.Currency,
			PaymentStatus:   "success",
			ProviderOrderID: payload.Data.Reference,
			Provider:        "PAYSTACK",
			SubscriptionID:  subscriptionId,
		}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to add payment detail", "Details", map[string]any{
				"handler":    handler,
				"error":      err,
				"msg":        msg,
				"statusCode": statusCode,
				"user_id":    user_id,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if err := qtx.UpdateUserPremiumStatus(ctx, database.UpdateUserPremiumStatusParams{
			ID:      user_id,
			Premium: true,
		}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to update user premium status", "Details", map[string]any{
				"handler":    handler,
				"error":      err,
				"msg":        msg,
				"statusCode": statusCode,
				"user_id":    user_id,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if err := qtx.EndTrialSubscription(ctx, user_id); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to end the free trial", "Details", map[string]any{"handler": handler, "error": err, "user_id": user_id})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if plan.SubType == "premium-pro" {
			replaced, err := qtx.SupersedePremiumSubscriptions(ctx, database.SupersedePremiumSubscriptionsParams{
				UserID:        user_id,
				ProviderSubID: providerSubID,
			})
			if err != nil {
				h.Logger.ErrorContext(ctx, "Failed to retire the old premium subscription", "Details", map[string]any{"handler": handler, "error": err, "user_id": user_id})
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
			}
			supersededSubs = replaced
		}

	case "subscription.disable":
		h.Logger.InfoContext(ctx, "Received subscription disable event from paystack", "Details", map[string]any{
			"handler": handler,
			"payload": payload,
		})

		if payload.Data.SubscriptionCode == "" {
			h.Logger.ErrorContext(ctx, "Missing subscription code in paystack disable event", "Details", map[string]any{
				"handler": handler,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook payload", nil)
		}

		if err := qtx.DisableUserSubscription(ctx, payload.Data.SubscriptionCode); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to disable user subscription", "Details", map[string]any{
				"handler":           handler,
				"error":             err,
				"msg":               msg,
				"statusCode":        statusCode,
				"subscription_code": payload.Data.SubscriptionCode,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		updatedUserID, err := qtx.UpdateUserPremiumStatusViaEmail(ctx, database.UpdateUserPremiumStatusViaEmailParams{
			Email:   payload.Data.Customer.Email,
			Premium: false,
		})
		if err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to update user premium status", "Details", map[string]any{
				"handler":    handler,
				"error":      err,
				"msg":        msg,
				"statusCode": statusCode,
				"email":      payload.Data.Customer.Email,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}
		invalidatedUserID = updatedUserID

		if err := qtx.RecomputeUserPremium(ctx, updatedUserID); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to recompute premium status", "Details", map[string]any{"handler": handler, "error": err})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "Failed to commit transaction", "Details", map[string]any{
			"handler": handler,
			"error":   err,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
	}

	if invalidatedUserID != uuid.Nil {
		cacheKey := utils.UserDetailkey(invalidatedUserID.String())
		cache.UserDetailsCache.Delete(cacheKey)
	}

	h.stopReplacedSubscriptions(ctx, supersededSubs)

	return utils.SuccessResponse(c, http.StatusOK, "Webhook processed successfully", nil, nil)
}
