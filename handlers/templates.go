package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

type templateResponse struct {
	Key         string          `json:"key"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Tier        string          `json:"tier"`
	Config      json.RawMessage `json:"config"`
	Available   bool            `json:"available"` // can the current account use it?
}

// GetInvoiceTemplates returns every template and marks the ones the account's plan includes:
// free = Classic, premium = 10 templates, premium pro = all 20.
func (h *Handler) GetInvoiceTemplates(c echo.Context) error {
	ctx := c.Request().Context()

	userID, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user id", err.Error())
	}

	plan, err := h.DB.CheckPremiumType(ctx, userID)
	if err != nil {
		plan = "free"
	}

	rows, err := h.DB.GetInvoiceTemplates(ctx)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to load invoice templates", "Handler", "GetInvoiceTemplates", "Error", err)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	out := make([]templateResponse, 0, len(rows))
	for _, t := range rows {
		available := t.Tier == "free" ||
			(t.Tier == "premium" && (plan == "premium" || plan == "premium-pro")) ||
			(t.Tier == "premium-pro" && plan == "premium-pro")
		out = append(out, templateResponse{Key: t.Key, Name: t.Name, Description: t.Description, Tier: t.Tier, Config: t.Config, Available: available})
	}

	return utils.SuccessResponse(c, 200, "Templates retrieved successfully", out, map[string]any{"plan": plan})
}
