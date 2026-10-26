package handlers

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

func (h *Handler) ownsBusiness(ctx context.Context, businessID, userID uuid.UUID) bool {
	ok, err := h.DB.BusinessBelongsToUser(ctx, database.BusinessBelongsToUserParams{ID: businessID, UserID: userID})
	return err == nil && ok
}

func (h *Handler) canAccessInvoice(c echo.Context, invoiceID, userID uuid.UUID) bool {
	scope, err := h.DB.GetInvoiceScope(c.Request().Context(), invoiceID)
	if err != nil || scope.UserID != userID {
		return false
	}
	if utils.IsManager(c) {
		return scope.BusinessID.Valid && utils.ManagerCanAccessBusiness(c, uuid.UUID(scope.BusinessID.Bytes))
	}
	return true
}

func (h *Handler) managerCanAccessInvoice(c echo.Context, invoiceID, userID uuid.UUID) bool {
	if !utils.IsManager(c) {
		return true
	}
	return h.canAccessInvoice(c, invoiceID, userID)
}

func (h *Handler) managerCanAccessReceipt(c echo.Context, receiptID, userID uuid.UUID) bool {
	if !utils.IsManager(c) {
		return true
	}
	scope, err := h.DB.GetReceiptScope(c.Request().Context(), receiptID)
	if err != nil || scope.InvoiceUserID != userID || !scope.BusinessID.Valid {
		return false
	}
	return utils.ManagerCanAccessBusiness(c, uuid.UUID(scope.BusinessID.Bytes))
}

func (h *Handler) resolveTemplate(ctx context.Context, userID uuid.UUID, key string) (string, int, string) {
	if key == "" {
		return "", 0, ""
	}

	tpl, err := h.DB.GetInvoiceTemplateByKey(ctx, key)
	if err != nil {
		return "", http.StatusBadRequest, "That invoice template does not exist"
	}

	if tpl.Tier == "free" {
		return tpl.Key, 0, ""
	}

	planType, err := h.DB.CheckPremiumType(ctx, userID)
	if err != nil {
		planType = ""
	}

	switch tpl.Tier {
	case "premium":
		if planType == "premium" || planType == "premium-pro" {
			return tpl.Key, 0, ""
		}
	case "premium-pro":
		if planType == "premium-pro" {
			return tpl.Key, 0, ""
		}
	}

	return "", http.StatusForbidden, "Your current plan does not include this template"
}
