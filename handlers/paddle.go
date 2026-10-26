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
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo"
)

func (h *Handler) checkCanSubscribe(c echo.Context, userID uuid.UUID, wantedType string) (int, string) {
	ctx := c.Request().Context()

	current, err := h.DB.CheckPaidPlanType(ctx, userID)
	if err != nil {
		return 0, ""
	}

	if current == "premium" && wantedType == "premium-pro" {
		return 0, ""
	}
	return http.StatusConflict, "You have an active subscription already"
}

func (h *Handler) stopReplacedSubscriptions(ctx context.Context, subs []database.SupersedePremiumSubscriptionsRow) {
	for _, s := range subs {
		var err error
		switch strings.ToUpper(s.Provider) {
		case "PAYSTACK":
			if strings.HasPrefix(s.ProviderSubID, "SUB_") {
				err = h.Paystack.DisableSubscription(ctx, s.ProviderSubID)
			}
		case "PADDLE":
			if h.Paddle != nil && strings.HasPrefix(s.ProviderSubID, "sub_") {
				err = h.Paddle.CancelSubscription(ctx, s.ProviderSubID)
			}
		}
		if err != nil {
			h.Logger.ErrorContext(ctx, "Could not stop the replaced subscription at the provider. Cancel it by hand",
				"provider", s.Provider, "subscription", s.ProviderSubID, "error", err)
		}
	}
}

func (h *Handler) InitiateSubscriptionOnPaddle(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "InitiateSubscriptionOnPaddle"

	if h.Paddle == nil {
		return utils.ErrorResponse(c, http.StatusServiceUnavailable, "Paddle payments are not available right now", nil)
	}

	priceID := strings.TrimSpace(c.QueryParam("price_id"))
	if priceID == "" {
		return utils.ErrorResponse(c, 400, "Empty or invalid price_id param", nil)
	}

	userID, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		return utils.ErrorResponse(c, 400, "Empty or invalid user id param", nil)
	}

	plan, err := h.DB.GetPlanByPriceID(ctx, priceID)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.InfoContext(ctx, "Unknown or inactive paddle price", "Handler", handler, "price_id", priceID)
		return utils.ErrorResponse(c, statusCode, msg, nil)
	}

	if status, msg := h.checkCanSubscribe(c, userID, plan.SubType); status != 0 {
		return utils.ErrorResponse(c, status, msg, http.StatusText(status))
	}

	txnID, checkoutURL, err := h.Paddle.CreateTransaction(ctx, plan.PriceID, map[string]any{
		"user_id":   userID.String(),
		"plan_id":   plan.ID.String(),
		"sub_type":  plan.SubType,
		"plan_name": plan.PlanName,
	})
	if err != nil {
		h.Logger.ErrorContext(ctx, "Failed to create paddle transaction", "Handler", handler, "error", err, "user_id", userID)
		return utils.ErrorResponse(c, 500, "An error occured", nil)
	}

	var amount pgtype.Numeric
	_ = amount.Scan(fmt.Sprintf("%.2f", numericToFloat(plan.Price)))
	if err := h.DB.AddPaymentDetail(ctx, database.AddPaymentDetailParams{
		UserID:          userID,
		AmountPaid:      amount,
		Currency:        "USD",
		PaymentStatus:   "pending",
		ProviderOrderID: txnID,
		Provider:        "PADDLE",
	}); err != nil {
		h.Logger.ErrorContext(ctx, "Failed to add paddle payment detail", "Handler", handler, "error", err)
		return utils.ErrorResponse(c, 500, "An error occured", nil)
	}

	h.Logger.InfoContext(ctx, "Paddle checkout created", "Handler", handler, "user_id", userID, "plan", plan.PlanName)
	return utils.SuccessResponse(c, 200, "Paddle checkout created successfully", checkoutURL, nil)
}

func numericToFloat(n pgtype.Numeric) float64 {
	v, err := n.Float64Value()
	if err != nil || !v.Valid {
		return 0
	}
	return v.Float64
}

// ---- webhook --------------------------------------------------------------------------------

type paddleEvent struct {
	EventID   string          `json:"event_id"`
	EventType string          `json:"event_type"`
	Data      json.RawMessage `json:"data"`
}

type paddleCustomData struct {
	UserID  string `json:"user_id"`
	PlanID  string `json:"plan_id"`
	SubType string `json:"sub_type"`
}

type paddleTransaction struct {
	ID             string           `json:"id"`
	Status         string           `json:"status"`
	SubscriptionID string           `json:"subscription_id"`
	CurrencyCode   string           `json:"currency_code"`
	CustomData     paddleCustomData `json:"custom_data"`
	BillingPeriod  *struct {
		EndsAt string `json:"ends_at"`
	} `json:"billing_period"`
	Details struct {
		Totals struct {
			Total string `json:"total"`
		} `json:"totals"`
	} `json:"details"`
}

type paddleSubscription struct {
	ID                   string           `json:"id"`
	Status               string           `json:"status"`
	CustomData           paddleCustomData `json:"custom_data"`
	CurrentBillingPeriod *struct {
		EndsAt string `json:"ends_at"`
	} `json:"current_billing_period"`
}

func (h *Handler) PaddleWebhookHandler(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "PaddleWebhookHandler"

	if h.Paddle == nil {
		return utils.ErrorResponse(c, http.StatusServiceUnavailable, "Paddle is not configured", nil)
	}

	rawBody, err := io.ReadAll(http.MaxBytesReader(c.Response(), c.Request().Body, 1<<20))
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Failed to read request body", nil)
	}

	if !h.Paddle.VerifySignature(c.Request().Header.Get("Paddle-Signature"), rawBody, time.Now()) {
		h.Logger.ErrorContext(ctx, "Invalid paddle webhook signature", "handler", handler, "ip", utils.ClientIP(c))
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid paddle signature", nil)
	}

	var event paddleEvent
	if err := json.Unmarshal(rawBody, &event); err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid paddle payload", nil)
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
	}
	defer tx.Rollback(ctx)
	qtx := h.DB.WithTx(tx)

	var affectedUser uuid.UUID
	var replaced []database.SupersedePremiumSubscriptionsRow

	switch event.EventType {
	case "transaction.completed":
		var txn paddleTransaction
		if err := json.Unmarshal(event.Data, &txn); err != nil {
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid paddle payload", nil)
		}

		userID, err := uuid.Parse(txn.CustomData.UserID)
		planID, perr := uuid.Parse(txn.CustomData.PlanID)
		if err != nil || perr != nil {
			h.Logger.WarnContext(ctx, "Paddle transaction without our custom data, ignored", "handler", handler, "txn", txn.ID)
			return utils.SuccessResponse(c, http.StatusOK, "Ignored", nil, nil)
		}

		plan, err := qtx.GetPlan(ctx, planID)
		if err != nil {
			h.Logger.ErrorContext(ctx, "Plan for paddle transaction not found", "handler", handler, "plan_id", planID, "error", err)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		periodEnd := time.Now().AddDate(0, int(plan.DurationMonths), 0)
		if txn.BillingPeriod != nil {
			if t, err := time.Parse(time.RFC3339, txn.BillingPeriod.EndsAt); err == nil {
				periodEnd = t
			}
		}

		providerSubID := txn.SubscriptionID
		if providerSubID == "" {
			providerSubID = txn.ID
		}

		sub, err := qtx.CreateUserSubscription(ctx, database.CreateUserSubscriptionParams{
			UserID:        userID,
			PlanID:        pgtype.UUID{Bytes: plan.ID, Valid: true},
			ProviderSubID: providerSubID,
			PlanName:      plan.PlanName,
			Provider:      "PADDLE",
			Status:        "active",
			PeriodEnd:     pgtype.Timestamptz{Time: periodEnd, Valid: true},
			SubType:       plan.SubType,
		})
		if err != nil {
			h.Logger.ErrorContext(ctx, "Failed to save paddle subscription", "handler", handler, "error", err)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		var amount pgtype.Numeric
		if cents, ok := new(pgtype.Numeric), true; ok {
			if err := cents.Scan(txn.Details.Totals.Total); err == nil {
				f, _ := cents.Float64Value()
				_ = amount.Scan(fmt.Sprintf("%.2f", f.Float64/100.0))
			}
		}
		if !amount.Valid {
			_ = amount.Scan(fmt.Sprintf("%.2f", numericToFloat(plan.Price)))
		}

		if err := qtx.AddPaymentDetail(ctx, database.AddPaymentDetailParams{
			UserID:          userID,
			AmountPaid:      amount,
			Currency:        strings.ToUpper(txn.CurrencyCode),
			PaymentStatus:   "success",
			ProviderOrderID: txn.ID,
			Provider:        "PADDLE",
			SubscriptionID:  pgtype.UUID{Bytes: sub.ID, Valid: true},
		}); err != nil {
			h.Logger.ErrorContext(ctx, "Failed to save paddle payment", "handler", handler, "error", err)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if err := qtx.UpdateUserPremiumStatus(ctx, database.UpdateUserPremiumStatusParams{ID: userID, Premium: true}); err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if err := qtx.EndTrialSubscription(ctx, userID); err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}

		if plan.SubType == "premium-pro" {
			replaced, err = qtx.SupersedePremiumSubscriptions(ctx, database.SupersedePremiumSubscriptionsParams{UserID: userID, ProviderSubID: providerSubID})
			if err != nil {
				return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
			}
		}
		affectedUser = userID

	case "subscription.updated", "subscription.canceled", "subscription.past_due":
		var sub paddleSubscription
		if err := json.Unmarshal(event.Data, &sub); err != nil {
			return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid paddle payload", nil)
		}

		existing, err := qtx.GetSubscriptionByProviderID(ctx, sub.ID)
		if err != nil {
			return utils.SuccessResponse(c, http.StatusOK, "Ignored", nil, nil)
		}

		periodEnd := existing.PeriodEnd
		if sub.CurrentBillingPeriod != nil {
			if t, err := time.Parse(time.RFC3339, sub.CurrentBillingPeriod.EndsAt); err == nil {
				periodEnd = pgtype.Timestamptz{Time: t, Valid: true}
			}
		}

		newStatus := ""
		if sub.Status == "canceled" {
			newStatus = "cancelled"
			periodEnd = pgtype.Timestamptz{Time: time.Now(), Valid: true}
		}

		userID, err := qtx.UpdateSubscriptionFromProvider(ctx, database.UpdateSubscriptionFromProviderParams{
			ProviderSubID: sub.ID,
			PeriodEnd:     periodEnd,
			Column3:       newStatus,
		})
		if err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}
		affectedUser = userID

	default:
		return utils.SuccessResponse(c, http.StatusOK, "Event ignored", nil, nil)
	}

	if affectedUser != uuid.Nil {
		if err := qtx.RecomputeUserPremium(ctx, affectedUser); err != nil {
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Unable to process webhook", nil)
	}

	if affectedUser != uuid.Nil {
		cache.UserDetailsCache.Delete(utils.UserDetailkey(affectedUser.String()))
	}
	h.stopReplacedSubscriptions(ctx, replaced)

	h.Logger.InfoContext(ctx, "Paddle webhook processed", "handler", handler, "event", event.EventType, "event_id", event.EventID)
	return utils.SuccessResponse(c, http.StatusOK, "Webhook processed successfully", nil, nil)
}
