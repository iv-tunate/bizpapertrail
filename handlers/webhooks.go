package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/iv-tunate/bizpapertrail/internal/models"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

func (h *Handler) PaystackSubscriptionWebhookHandler(c echo.Context) error{
	fmt.Println("Paystack Webhook hit successfully!!!!!!!!!!!1")
	handler := "PaystackSubscriptionWebhookHandler"
	ctx := c.Request().Context()

	signature := c.Request().Header.Get("x-paystack-signature")
	if signature == " " {
		h.Logger.ErrorContext(ctx, "Empty paystack header signature", "Details", map[string]any{
			"handler": handler,
			"ip": c.RealIP(),
			"url": c.Path(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Paystack header signature", nil)
	}

	body := c.Request().Body
	defer body.Close()
	rawBody, err := io.ReadAll(body)
	if err != nil{
		h.Logger.ErrorContext(ctx, "Failed to read paystack request body", "Details", map[string]any{
			"handler": handler,
			"ip": c.RealIP(),
			"url": c.Path(),
			"error": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Failed to read paystack request body", nil)
	}

	ok := h.Paystack.VerifyPaystackSignature(rawBody, signature)

	if !ok{
		h.Logger.ErrorContext(ctx, "Invalid paystack request signature", "Details", map[string]any{
			"handler": handler,
			"ip": c.RealIP(),
			"url": c.Path(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid paystack request signature", nil)
	}

	c.JSON(http.StatusOK, nil)

	var payload models.PaystackWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		h.Logger.ErrorContext(ctx, "Failed to unmarshal webhook payload", "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid JSON data", nil)
	}

	switch payload.Event{
	case "charge.success":
		h.Logger.InfoContext(ctx, "Recieved subscription payment from paystack", "Details", map[string]any{
			"Location": handler,
			"payload": payload,
		})
	}
	return  utils.SuccessResponse(c, http.StatusOK, "Paystack request signature verified successfully", nil, nil)
}