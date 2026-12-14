package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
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
	var disablePaystackSubCode string

	switch payload.Event {
	case "charge.success":
		h.Logger.InfoContext(ctx, "Received charge success event from paystack", "Details", map[string]any{
			"handler": handler,
			"payload": payload,
		})

		var userID uuid.UUID
		if uidStr, ok := payload.Data.Metadata["user_id"].(string); ok && uidStr != "" {
			userID, _ = uuid.Parse(uidStr)
		}
		if userID == uuid.Nil {
			email := strings.ToLower(strings.TrimSpace(payload.Data.Customer.Email))
			if email == "" {
				h.Logger.ErrorContext(ctx, "Paystack payment has neither user_id metadata nor customer email", "Details", map[string]any{
					"handler":   handler,
					"reference": payload.Data.Reference,
				})
				return utils.SuccessResponse(c, http.StatusOK, "Webhook received", nil, nil)
			}
			uid, err := h.DB.GetUserIDByEmail(ctx, email)
			if err != nil {
				h.Logger.ErrorContext(ctx, "Paystack payment could not be matched to a user by email", "Details", map[string]any{
					"handler":   handler,
					"email":     email,
					"reference": payload.Data.Reference,
					"error":     err,
				})
				return utils.SuccessResponse(c, http.StatusOK, "Webhook received", nil, nil)
			}
			userID = uid
		}
		invalidatedUserID = userID

		// Idempotency: skip duplicate webhook deliveries for the same payment reference.
		if done, err := qtx.PaymentAlreadyRecorded(ctx, payload.Data.Reference); err == nil && done {
			h.Logger.InfoContext(ctx, "Paystack payment already processed", "Details", map[string]any{"handler": handler, "reference": payload.Data.Reference})
			return utils.SuccessResponse(c, http.StatusOK, "Webhook processed successfully", nil, nil)
		}

		var plan database.SubscriptionPlan
		if pidStr, ok := payload.Data.Metadata["plan_id"].(string); ok && pidStr != "" {
			if pid, err := uuid.Parse(pidStr); err == nil {
				plan, _ = qtx.GetPlan(ctx, pid)
			}
		}
		if plan.ID == uuid.Nil {
			planCode := payload.Data.Plan.PlanCode
			if planCode == "" {
				h.Logger.ErrorContext(ctx, "Paystack payment has no plan_id in metadata or plan_code in payload", "Details", map[string]any{
					"handler":   handler,
					"reference": payload.Data.Reference,
				})
				return utils.SuccessResponse(c, http.StatusOK, "Webhook received", nil, nil)
			}
			p, err := h.DB.GetPlanByCodeAny(ctx, planCode)
			if err != nil {
				h.Logger.ErrorContext(ctx, "Plan code from Paystack payment not found in database", "Details", map[string]any{
					"handler":   handler,
					"plan_code": planCode,
					"error":     err,
				})
				return utils.SuccessResponse(c, http.StatusOK, "Webhook received", nil, nil)
			}
			plan = p
		}

		var periodEnd pgtype.Timestamptz
		if payload.Data.NextPaymentDate != "" {
			_ = periodEnd.Scan(payload.Data.NextPaymentDate)
		}
		if !periodEnd.Valid {
			periodEnd = pgtype.Timestamptz{
				Time:  time.Now().AddDate(0, int(plan.DurationMonths), 0),
				Valid: true,
			}
		}

		// 4. Resolve Provider Subscription ID.
		// On initial payment, subscription_code is empty (it arrives via subscription.create later).
		// On renewals, subscription_code is also empty. We look up the user's latest Paystack
		// subscription (regardless of expiry) to reuse the real SUB_... code so the ON CONFLICT
		// updates the existing row instead of inserting a duplicate.
		providerSubID := payload.Data.SubscriptionCode
		if providerSubID == "" {
			latest, err := qtx.GetLatestPaystackSubscription(ctx, userID)
			if err == nil && strings.HasPrefix(latest.ProviderSubID, "SUB_") {
				providerSubID = latest.ProviderSubID
			} else {
				// First-time payment: no SUB_ code yet. Use the payment reference as a
				// temporary placeholder; subscription.create will overwrite it with the real code.
				providerSubID = payload.Data.Reference
			}
		}
		if providerSubID == "" {
			providerSubID = uuid.New().String()
		}

		// 5. Create or update the user subscription.
		userSubscription, err := qtx.CreateUserSubscription(ctx, database.CreateUserSubscriptionParams{
			UserID:        userID,
			PlanID:        pgtype.UUID{Bytes: plan.ID, Valid: true},
			ProviderSubID: providerSubID,
			Status:        "active",
			Provider:      "PAYSTACK",
			PlanName:      plan.PlanName,
			PeriodEnd:     periodEnd,
			SubType:       plan.SubType,
		})
		if err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to create user subscription", "Details", map[string]any{
				"handler":    handler,
				"error":      err.Error(),
				"msg":        msg,
				"statusCode": statusCode,
				"user_id":    userID,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		// 6. Record auto_renew preference.
		autoRenew := false
		if ar, ok := payload.Data.Metadata["auto_renew"].(bool); ok {
			autoRenew = ar
		} else if arStr, ok := payload.Data.Metadata["auto_renew"].(string); ok {
			autoRenew = arStr == "true" || arStr == "1"
		} else {
			if latest, err := qtx.GetLatestPaystackSubscription(ctx, userID); err == nil {
				autoRenew = latest.AutoRenew
			}
		}
		_ = qtx.SetAutoRenew(ctx, database.SetAutoRenewParams{
			UserID:    userID,
			AutoRenew: autoRenew,
		})

		var amount pgtype.Numeric
		if err := amount.Scan(fmt.Sprintf("%.2f", float64(payload.Data.Amount)/100.0)); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to parse transaction amount", "Details", map[string]any{
				"handler": handler,
				"error":   err,
				"user_id": userID,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook payload", nil)
		}

		if err := qtx.AddPaymentDetail(ctx, database.AddPaymentDetailParams{
			UserID:          userID,
			AmountPaid:      amount,
			Currency:        payload.Data.Currency,
			PaymentStatus:   "success",
			ProviderOrderID: payload.Data.Reference,
			Provider:        "PAYSTACK",
			SubscriptionID:  pgtype.UUID{Bytes: userSubscription.ID, Valid: true},
		}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to add payment detail", "Details", map[string]any{
				"handler":    handler,
				"error":      err,
				"msg":        msg,
				"statusCode": statusCode,
				"user_id":    userID,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if err := qtx.UpdateUserPremiumStatus(ctx, database.UpdateUserPremiumStatusParams{
			ID:      userID,
			Premium: true,
		}); err != nil {
			statusCode, msg := utils.ParseDbError(err)
			h.Logger.ErrorContext(ctx, "Failed to update user premium status", "Details", map[string]any{
				"handler":    handler,
				"error":      err,
				"msg":        msg,
				"statusCode": statusCode,
				"user_id":    userID,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if err := qtx.EndTrialSubscription(ctx, userID); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to end the free trial", "Details", map[string]any{"handler": handler, "error": err, "user_id": userID})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if plan.SubType == "premium-pro" {
			replaced, err := qtx.SupersedePremiumSubscriptions(ctx, database.SupersedePremiumSubscriptionsParams{
				UserID:        userID,
				ProviderSubID: providerSubID,
			})
			if err != nil {
				h.Logger.ErrorContext(ctx, "Failed to retire the old premium subscription", "Details", map[string]any{"handler": handler, "error": err, "user_id": userID})
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
			}
			supersededSubs = replaced
		}

	case "subscription.create":
		h.Logger.InfoContext(ctx, "Received subscription create event from paystack", "Details", map[string]any{
			"handler": handler,
			"payload": payload,
		})

		// subscription.create is the only Paystack event that carries the real SUB_... code.
		// Paystack does NOT include our custom metadata here, so we find the user via email.
		if payload.Data.SubscriptionCode == "" || payload.Data.Customer.Email == "" {
			h.Logger.ErrorContext(ctx, "subscription.create missing subscription_code or customer email", "Details", map[string]any{
				"handler": handler,
			})
			return utils.SuccessResponse(c, http.StatusOK, "Webhook received", nil, nil)
		}

		email := strings.ToLower(strings.TrimSpace(payload.Data.Customer.Email))
		userID, err := h.DB.GetUserIDByEmail(ctx, email)
		if err != nil {
			h.Logger.ErrorContext(ctx, "subscription.create: user not found by email", "Details", map[string]any{
				"handler": handler,
				"email":   email,
				"error":   err,
			})
			return utils.SuccessResponse(c, http.StatusOK, "Webhook received", nil, nil)
		}

		// SetPaystackSubscriptionCode only updates rows where provider_sub_id does NOT already
		// start with SUB_, so calling it twice is safe (idempotent).
		rows, err := qtx.SetPaystackSubscriptionCode(ctx, database.SetPaystackSubscriptionCodeParams{
			UserID:        userID,
			ProviderSubID: payload.Data.SubscriptionCode,
		})
		if err != nil {
			h.Logger.ErrorContext(ctx, "subscription.create: failed to store subscription code", "Details", map[string]any{
				"handler":           handler,
				"error":             err.Error(),
				"user_id":           userID,
				"subscription_code": payload.Data.SubscriptionCode,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if rows == 0 {
			exists, err := qtx.PaystackSubscriptionExists(ctx, payload.Data.SubscriptionCode)
			if err == nil && exists {
				h.Logger.InfoContext(ctx, "subscription.create: subscription code already recorded", "Details", map[string]any{
					"handler":           handler,
					"user_id":           userID,
					"subscription_code": payload.Data.SubscriptionCode,
				})
				return utils.SuccessResponse(c, http.StatusOK, "Webhook processed successfully", nil, nil)
			}

			// charge.success has not committed the active subscription row yet.
			// Return 500 so Paystack retries after charge.success records the subscription and auto_renew preference.
			h.Logger.InfoContext(ctx, "subscription.create: waiting for charge.success before recording subscription code", "Details", map[string]any{
				"handler":           handler,
				"user_id":           userID,
				"subscription_code": payload.Data.SubscriptionCode,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Waiting for payment confirmation", nil)
		}

		// Read the user's auto_renew preference from the subscription we just updated.
		activeSub, err := qtx.GetActiveUserSubscription(ctx, userID)
		if err != nil {
			h.Logger.ErrorContext(ctx, "subscription.create: failed to load active subscription for auto_renew check", "Details", map[string]any{
				"handler":           handler,
				"error":             err.Error(),
				"user_id":           userID,
				"subscription_code": payload.Data.SubscriptionCode,
			})
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		// If the user did not opt in to auto-renewal, defer disabling at Paystack until after
		// tx.Commit succeeds so we never cancel a subscription whose DB transaction failed.
		if !activeSub.AutoRenew {
			disablePaystackSubCode = payload.Data.SubscriptionCode
		}

		invalidatedUserID = userID

	case "subscription.disable":
		h.Logger.InfoContext(ctx, "Received subscription disable event from paystack", "Details", map[string]any{
			"handler": handler,
			"payload": payload,
		})

		if payload.Data.SubscriptionCode == "" && payload.Data.Customer.Email == "" {
			h.Logger.ErrorContext(ctx, "subscription.disable has no subscription code or email", "Details", map[string]any{
				"handler": handler,
			})
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack webhook payload", nil)
		}

		if payload.Data.SubscriptionCode != "" {
			if err := qtx.DisableUserSubscription(ctx, payload.Data.SubscriptionCode); err != nil {
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "Failed to disable user subscription by code", "Details", map[string]any{
					"handler":           handler,
					"error":             err,
					"msg":               msg,
					"statusCode":        statusCode,
					"subscription_code": payload.Data.SubscriptionCode,
				})
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
			}
		}

		email := strings.ToLower(strings.TrimSpace(payload.Data.Customer.Email))
		if email != "" {
			userID, err := h.DB.GetUserIDByEmail(ctx, email)
			if err == nil {
				invalidatedUserID = userID
				if err := qtx.RecomputeUserPremium(ctx, userID); err != nil {
					h.Logger.ErrorContext(ctx, "Failed to recompute premium status", "Details", map[string]any{"handler": handler, "error": err})
					return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
				}
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "Failed to commit transaction", "Details", map[string]any{
			"handler": handler,
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
	}

	if disablePaystackSubCode != "" {
		subCode := disablePaystackSubCode
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := h.Paystack.DisableSubscription(bgCtx, subCode); err != nil {
				h.Logger.ErrorContext(context.Background(), "subscription.create: could not disable Paystack auto-renewal — disable manually if needed", "Details", map[string]any{
					"handler":           handler,
					"subscription_code": subCode,
					"error":             err.Error(),
				})
			} else {
				h.Logger.InfoContext(context.Background(), "subscription.create: Paystack auto-renewal disabled", "Details", map[string]any{
					"handler":           handler,
					"subscription_code": subCode,
				})
			}
		}()
	}

	if invalidatedUserID != uuid.Nil {
		cache.UserDetailsCache.Delete(utils.UserDetailkey(invalidatedUserID.String()))
	}

	h.stopReplacedSubscriptions(ctx, supersededSubs)

	return utils.SuccessResponse(c, http.StatusOK, "Webhook processed successfully", nil, nil)
}
