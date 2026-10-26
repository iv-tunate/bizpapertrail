package handlers

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/models"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo"
)

func (h *Handler) CreateInvoice(c echo.Context) error {
	handler := "CreateInvoice"
	ctx := context.Background()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	business_id, err := uuid.Parse(c.QueryParam("business_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid business id", "Details", map[string]any{
			"Location":   handler,
			"BusinessId": business_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "an error occurred", err.Error())
	}

	params := &models.CreateInvoiceRequest{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing invoice parameter(s). Check and try again", err)
	}

	if !h.ownsBusiness(ctx, business_id, user_id) || !utils.ManagerCanAccessBusiness(c, business_id) {
		return utils.ErrorResponse(c, http.StatusForbidden, "You do not have access to this business", http.StatusText(http.StatusForbidden))
	}

	templateKey, tplStatus, tplMsg := h.resolveTemplate(ctx, user_id, params.TemplateKey)
	if tplStatus != 0 {
		return utils.ErrorResponse(c, tplStatus, tplMsg, http.StatusText(tplStatus))
	}
	if templateKey == "" {
		templateKey = "classic"
	}

	tx, err := h.Pool.Begin(ctx)
	defer tx.Rollback(ctx)

	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
			"Error Details", map[string]any{
				"Handler": handler,
				"Error":   err,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	qtx := h.DB.WithTx(tx)
	business_cachekey := fmt.Sprintf("User::%v::business_name", business_id)

	var business string
	businessName := cache.StringCache.Get(business_cachekey)
	if businessName == nil || businessName.Value() == "" {

		businessName, err := qtx.GetBusinessName(ctx, business_id)
		if err != nil {
			h.Logger.ErrorContext(ctx, "[ERROR] Failed to get business name", "Error", err.Error(), "Handler:", handler)
			return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get business name", "Internal Server Error")
		}
		business = businessName
	} else {
		business = businessName.Value()
	}

	cache.StringCache.Set(business_cachekey, business, 1*time.Hour)

	invoice_num, err := utils.GenerateInvoiceToken(business)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] Failed to generate secure invoice number", "Error", err, "Handler:", handler)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to initialize processing tracking ID", "Internal Server Error")
	}

	var discountNumeric pgtype.Numeric
	var taxNumeric pgtype.Numeric
	if params.Discount != nil {
		_ = discountNumeric.Scan(fmt.Sprintf("%.2f", *params.Discount))
	}

	if params.Tax != nil {
		_ = taxNumeric.Scan(fmt.Sprintf("%.2f", *params.Tax))
	}
	var dueDate pgtype.Date
	if params.DueDate != nil {
		dueDate = pgtype.Date{Time: *params.DueDate, Valid: true}
	}

	createdByName, _ := c.Get(utils.ActorNameKey).(string)

	invoice_id, err := qtx.CreateInvoice(ctx, database.CreateInvoiceParams{
		UserID:          user_id,
		InvoiceNumber:   invoice_num,
		BusinessID:      pgtype.UUID{Valid: true, Bytes: business_id},
		CustomerName:    params.CustomerName,
		CustomerEmail:   utils.SafeString(params.CustomerEmail),
		CustomerPhone:   params.CustomerPhone,
		DueDate:         dueDate,
		Discount:        discountNumeric,
		Tax:             taxNumeric,
		Notes:           utils.SafeString(params.Notes),
		DeliveryAddress: utils.SafeString(params.DeliveryAddress),
		PoNumber:        utils.SafeString(params.PoNumber),
		Status:          utils.SafeString(params.Status),
		TemplateKey:     templateKey,
		CreatedByName:   createdByName,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while saving invoice details", "Details:", map[string]any{
			"Error":    msg,
			"Location": handler,
			"Business": business,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	batchItems := make([]database.AddInvoiceItemsParams, len(params.Items))
	for i, item := range params.Items {
		var quantity, unit_price, total_price pgtype.Numeric

		if item.Quantity != nil {
			_ = quantity.Scan(fmt.Sprintf("%.2f", *item.Quantity))
		}
		if item.UnitPrice != nil {
			_ = unit_price.Scan(fmt.Sprintf("%.2f", *item.UnitPrice))
		}
		if item.Total != nil {
			_ = total_price.Scan(fmt.Sprintf("%.2f", *item.Total))
		}

		batchItems[i] = database.AddInvoiceItemsParams{
			InvoiceID: invoice_id,
			Name:      item.Name,
			Quantity:  quantity,
			Unit:      item.Unit,
			UnitPrice: unit_price,
			Total:     total_price,
			Currency:  item.Currency,
		}
	}
	_, err = qtx.AddInvoiceItems(ctx, batchItems)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while saving invoice item", "Details:", map[string]any{
			"Error":    msg,
			"Location": handler,
			"Business": business,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	invoiceIDStr := invoice_id.String()
	invoice_id_hash := base64.RawURLEncoding.EncodeToString([]byte(invoiceIDStr))

	signature := utils.GenerateHashSignature(invoiceIDStr)

	env := os.Getenv("ENV")
	feurlEnv := fmt.Sprintf("%v_FE_URL", env)
	feurl := os.Getenv(feurlEnv)

	invoice_url := fmt.Sprintf("%s/invoice/%s?sig=%s", feurl, invoice_id_hash, signature)

	err = qtx.UpdateInvoiceWithLink(ctx, database.UpdateInvoiceWithLinkParams{
		ID:          invoice_id,
		InvoiceLink: invoice_url,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while saving invoice item", "Details:", map[string]any{
			"Error":    msg,
			"Location": handler,
			"Business": business,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured while commiting the transaction",
			"Error Details", map[string]any{
				"Handler":  handler,
				"Error":    err,
				"Business": business,
				"user_id":  user_id,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	h.Logger.InfoContext(ctx, "Invoice creation successfully",
		"Details", map[string]any{
			"Handler":  handler,
			"Business": business,
			"user_id":  user_id,
		})
	return utils.SuccessResponse(c, http.StatusCreated, "Operation Successful", nil, nil)
}

func (h *Handler) UpdateInvoice(c echo.Context) error {
	handler := "UpdateInvoice"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	params := &models.UpdateInvoiceRequest{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing invoice parameter(s). Check and try again", err)
	}

	invoice_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid invoice id", "Details", map[string]any{
			"Location":   handler,
			"UserId":     user_id,
			"invoice_id": invoice_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	tx, err := h.Pool.Begin(ctx)
	defer tx.Rollback(ctx)

	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured",
			"Error Details", map[string]any{
				"Handler": handler,
				"Error":   err,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	qtx := h.DB.WithTx(tx)

	if !h.canAccessInvoice(c, invoice_id, user_id) ||
		!h.ownsBusiness(ctx, params.BusinessID, user_id) ||
		!utils.ManagerCanAccessBusiness(c, params.BusinessID) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Invoice not found", http.StatusText(http.StatusNotFound))
	}

	templateKey, tplStatus, tplMsg := h.resolveTemplate(ctx, user_id, params.TemplateKey)
	if tplStatus != 0 {
		return utils.ErrorResponse(c, tplStatus, tplMsg, http.StatusText(tplStatus))
	}

	var discountNumeric pgtype.Numeric
	var taxNumeric pgtype.Numeric
	if params.Discount != nil {
		_ = discountNumeric.Scan(fmt.Sprintf("%.2f", *params.Discount))
	}

	if params.Tax != nil {
		_ = taxNumeric.Scan(fmt.Sprintf("%.2f", *params.Tax))
	}

	var dueDate pgtype.Date
	if params.DueDate != nil {
		dueDate = pgtype.Date{Time: *params.DueDate, Valid: true}
	}

	createdByName, _ := c.Get(utils.ActorNameKey).(string)

	invoice, err := qtx.UpdateInvoice(ctx, database.UpdateInvoiceParams{
		ID:              invoice_id,
		UserID:          user_id,
		BusinessID:      pgtype.UUID{Bytes: params.BusinessID, Valid: true},
		CustomerName:    params.CustomerName,
		CustomerEmail:   utils.SafeString(params.CustomerEmail),
		CustomerPhone:   params.CustomerPhone,
		DueDate:         dueDate,
		Status:          utils.SafeString(params.Status),
		DeliveryAddress: utils.SafeString(params.DeliveryAddress),
		Notes:           utils.SafeString(params.Notes),
		PoNumber:        utils.SafeString(params.PoNumber),
		Discount:        discountNumeric,
		Tax:             taxNumeric,
		Column14:        templateKey,
		Column15:        createdByName,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while updating invoice details", "Details:", map[string]any{
			"Error":        msg,
			"Location":     handler,
			"user_id":      user_id,
			"invoice_id":   invoice_id,
			"BusinessName": invoice.BusinessName,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	err = qtx.DeleteInvoiceItems(ctx, invoice_id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while deleting invoice item details for updating later", "Details:", map[string]any{
			"Error":        msg,
			"Location":     handler,
			"user_id":      user_id,
			"invoice_id":   invoice_id,
			"BusinessName": invoice.BusinessName,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	batchItems := make([]database.AddInvoiceItemsParams, len(params.Items))
	var quantity, unit_price, total_price pgtype.Numeric
	for i, item := range params.Items {
		if item.Quantity != nil {
			_ = quantity.Scan(fmt.Sprintf("%.2f", *item.Quantity))
		}

		if item.UnitPrice != nil {
			_ = unit_price.Scan(fmt.Sprintf("%.2f", *item.UnitPrice))
		}

		if item.Total != nil {
			_ = total_price.Scan(fmt.Sprintf("%.2f", *item.Total))
		}
		batchItems[i] = database.AddInvoiceItemsParams{
			InvoiceID: invoice_id,
			Name:      item.Name,
			Quantity:  quantity,
			Unit:      item.Unit,
			UnitPrice: unit_price,
			Total:     total_price,
			Currency:  params.Currency,
		}
	}
	_, err = qtx.AddInvoiceItems(ctx, batchItems)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while saving invoice items during update", "Details:", map[string]any{
			"Error":        msg,
			"Location":     handler,
			"user_id":      user_id,
			"invoice_id":   invoice_id,
			"BusinessName": invoice.BusinessName,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured while commiting the transaction",
			"Error Details", map[string]any{
				"Handler":      handler,
				"Error":        err,
				"user_id":      user_id,
				"invoice_id":   invoice_id,
				"BusinessName": invoice.BusinessName,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	h.Logger.InfoContext(ctx, "Invoice update successfully",
		"Details", map[string]any{
			"Handler":      handler,
			"user_id":      user_id,
			"invoice_id":   invoice_id,
			"BusinessName": invoice.BusinessName,
		})
	return utils.SuccessResponse(c, http.StatusAccepted, "Operation Successful", nil, nil)
}

func (h *Handler) GetUserInvoices(c echo.Context) error {
	handler := "GetUserInvoices"
	ctx := c.Request().Context()

	type queryParams struct {
		CreatedAt  time.Time `query:"created_at"`
		BusinessID string    `query:"business_id" validate:"required"`
	}

	params := &queryParams{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing query params. Check and try again", err)
	}

	bId, err := uuid.Parse(params.BusinessID)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}

	if params.CreatedAt.IsZero() {
		params.CreatedAt = time.Now()
	}

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	invoices, err := h.DB.GetUserInvoices(ctx, database.GetUserInvoicesParams{
		UserID:     user_id,
		BusinessID: pgtype.UUID{Bytes: bId, Valid: true},
		CreatedAt:  pgtype.Timestamptz{Time: params.CreatedAt, Valid: !params.CreatedAt.IsZero()},
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while fetching invoices for a user", "Details:", map[string]any{
			"Error":    msg,
			"Location": handler,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "User invoices fetched successfully",
		"Details", map[string]any{
			"Handler": handler,
			"user_id": user_id,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", invoices, nil)
}

func (h *Handler) GetArchivedUserInvoices(c echo.Context) error {
	handler := "GetArchivedUserInvoices"
	ctx := c.Request().Context()

	type queryParams struct {
		CreatedAt  time.Time `query:"created_at"`
		BusinessID string    `query:"business_id" validate:"required"`
	}

	params := &queryParams{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing query params. Check and try again", err)
	}

	bId, err := uuid.Parse(params.BusinessID)
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}

	if params.CreatedAt.IsZero() {
		params.CreatedAt = time.Now()
	}

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	invoices, err := h.DB.GetArchivedUserInvoices(ctx, database.GetArchivedUserInvoicesParams{
		UserID:     user_id,
		BusinessID: pgtype.UUID{Bytes: bId, Valid: true},
		CreatedAt:  pgtype.Timestamptz{Time: params.CreatedAt, Valid: !params.CreatedAt.IsZero()},
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while fetching archived invoices for a user", "Details:", map[string]any{
			"Error":    msg,
			"Location": handler,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}
	h.Logger.InfoContext(ctx, "Archived User invoices fetched successfully",
		"Details", map[string]any{
			"Handler": handler,
			"user_id": user_id,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", invoices, nil)
}

func (h *Handler) GetInvoiceById(c echo.Context) error {
	handler := "GetInvoiceById"
	ctx := c.Request().Context()

	invoice_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid invoice id", "Details", map[string]any{
			"Location":   handler,
			"invoice_id": invoice_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	userID, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	if !h.canAccessInvoice(c, invoice_id, userID) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Invoice not found", http.StatusText(http.StatusNotFound))
	}

	invoice, err := h.DB.GetInvoiceById(ctx, invoice_id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while Fetching invoice by Id", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"invoice_id": invoice_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Invoice fetched successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"invoice_id": invoice_id,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", invoice, nil)
}

func (h *Handler) DeleteInvoice(c echo.Context) error {
	handler := "DeleteInvoice"
	ctx := c.Request().Context()

	invoice_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid invoice id", "Details", map[string]any{
			"Location":   handler,
			"invoice_id": invoice_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	business_id, err := uuid.Parse(c.QueryParam("business_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid business id", "Details", map[string]any{
			"Location":    handler,
			"business_id": business_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}
	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	err = h.DB.DeleteInvoice(ctx, database.DeleteInvoiceParams{
		ID:     invoice_id,
		UserID: user_id,
		BusinessID: pgtype.UUID{
			Bytes: business_id,
			Valid: true,
		},
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while deleting invoice", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"invoice_id": invoice_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Invoice deleted successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"invoice_id": invoice_id,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", nil, nil)
}

func (h *Handler) UpdateInvoiceStatus(c echo.Context) error {
	handler := "UpdateInvoiceStatus"
	ctx := c.Request().Context()
	type jsonBody struct {
		Status string `json:"status" validate:"required,oneof=draft sent cancelled paid"`
	}

	params := &jsonBody{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing json body. Check and try again", err)
	}

	invoice_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid invoice id", "Details", map[string]any{
			"Location":   handler,
			"invoice_id": invoice_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}
	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	if !h.managerCanAccessInvoice(c, invoice_id, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Invoice not found", http.StatusText(http.StatusNotFound))
	}

	err = h.DB.UpdateInvoiceStatus(ctx, database.UpdateInvoiceStatusParams{
		ID:     invoice_id,
		UserID: user_id,
		Status: params.Status,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while updating invoice status", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"user_id":    user_id,
			"invoice_id": invoice_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Invoice status update successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"user_id":    user_id,
			"invoice_id": invoice_id,
		})
	return utils.SuccessResponse(c, http.StatusAccepted, "Operation Successful", nil, nil)
}

func (h *Handler) ArchiveInvoice(c echo.Context) error {
	handler := "ArchiveInvoice"
	ctx := c.Request().Context()

	invoice_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid invoice id", "Details", map[string]any{
			"Location":   handler,
			"invoice_id": invoice_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}
	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	if !h.managerCanAccessInvoice(c, invoice_id, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Invoice not found", http.StatusText(http.StatusNotFound))
	}

	err = h.DB.ArchiveInvoice(ctx, database.ArchiveInvoiceParams{
		ID:     invoice_id,
		UserID: user_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while archiving invoice", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"user_id":    user_id,
			"invoice_id": invoice_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Invoice archived successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"user_id":    user_id,
			"invoice_id": invoice_id,
		})
	return utils.SuccessResponse(c, http.StatusAccepted, "Operation Successful", nil, nil)
}

func (h *Handler) UnArchiveInvoice(c echo.Context) error {
	handler := "UnArchiveInvoice"
	ctx := c.Request().Context()

	invoice_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid invoice id", "Details", map[string]any{
			"Location":   handler,
			"invoice_id": invoice_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}
	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	if !h.managerCanAccessInvoice(c, invoice_id, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Invoice not found", http.StatusText(http.StatusNotFound))
	}

	err = h.DB.UnarchiveInvoice(ctx, database.UnarchiveInvoiceParams{
		ID:     invoice_id,
		UserID: user_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while un-archiving invoice", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"user_id":    user_id,
			"invoice_id": invoice_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Invoice unarchived successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"user_id":    user_id,
			"invoice_id": invoice_id,
		})
	return utils.SuccessResponse(c, http.StatusAccepted, "Operation Successful", nil, nil)
}

func (h *Handler) SendDueDateReminder(c echo.Context) error {
	handler := "SendDueDateReminder"
	ctx := c.Request().Context()

	type jsonBody struct {
		CustomerEmail string `json:"customer_email" validate:"required,email_regex"`
		CustomerName  string `json:"customer_name" validate:"required"`
		DueDate       string `json:"due_date"`
		BusinessName  string `json:"business_name" validate:"required"`
		Amount        string `json:"total_amount" validate:"required"`
		InvoiceNumber string `json:"invoice_number" validate:"required"`
	}

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   userId,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	invoice_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid invoice id", "Details", map[string]any{
			"Location":   handler,
			"invoice_id": invoice_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	params := &jsonBody{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse json body param", "details:", map[string]any{
			"error":         err,
			"user_id":       userId,
			"business name": params.BusinessName,
			"Location":      handler,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid json body param", nil)
	}

	premium, err := h.DB.CheckPremiumStatus(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to check premium status", "db_error", msg, "user_id", userId)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if !premium {
		h.Logger.WarnContext(ctx, "[WARN]: Attempt to send due date reminder by non premium user", "user_id", userId)
		return utils.ErrorResponse(c, http.StatusForbidden, "This is a premium feature meant for only pro users, kindly upgrade to premium", nil)
	}

	if !h.canAccessInvoice(c, invoice_id, userId) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Invoice not found", http.StatusText(http.StatusNotFound))
	}
	savedEmail, err := h.DB.GetInvoiceCustomerEmail(ctx, database.GetInvoiceCustomerEmailParams{ID: invoice_id, UserID: userId})
	if err != nil || savedEmail == "" {
		return utils.ErrorResponse(c, http.StatusBadRequest, "This invoice has no customer email saved. Add one first", nil)
	}
	params.CustomerEmail = savedEmail

	invoice_url, err := h.DB.GetInvoiceLink(ctx, invoice_id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured while fetching invoice link", "details:", map[string]any{
			"db_error":      msg,
			"error":         err,
			"user_id":       userId,
			"business name": params.BusinessName,
			"Location":      handler,
		})
		return utils.ErrorResponse(c, statusCode, "An error occured", http.StatusText(statusCode))
	}

	emailBody := mailer.InvoiceDueDateReminder(params.CustomerName, params.InvoiceNumber,
		params.DueDate, params.Amount, params.BusinessName, invoice_url)
	err = h.Mailer.SendMailWithBrevo(ctx, params.CustomerEmail, params.CustomerName,
		"Invoice Due Date Reminder", emailBody)
	if err != nil {
		h.Logger.ErrorContext(ctx, "An error occured while sending an invoice due date reminder mail",
			"Error Details", map[string]any{
				"Handler":       handler,
				"Error":         err,
				"user_id":       userId,
				"business name": params.BusinessName,
				"Location":      handler,
				"TO":            params.CustomerEmail,
			},
		)
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}

	h.Logger.InfoContext(ctx, "Invoice reminder mail sent successfully",
		"Details", map[string]any{
			"user_id":       userId,
			"business name": params.BusinessName,
			"Location":      handler,
			"TO":            params.CustomerEmail,
		})
	return utils.SuccessResponse(c, 200, "Reminder Successfully sent", nil, nil)
}

func (h *Handler) GetInvoiceByIdPublic(c echo.Context) error {
	handler := "GetInvoiceByIdPublic"
	ctx := c.Request().Context()

	invoice_id := c.Param("id")
	receivedSig := c.QueryParam("sig")

	if invoice_id == "" || receivedSig == "" {
		h.Logger.InfoContext(ctx, "Missing invoice id or signature", "Details", map[string]any{
			"Location": handler,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid invoice request", http.StatusText(http.StatusBadRequest))
	}

	decoded_bytes, err := base64.RawURLEncoding.DecodeString(invoice_id)
	if err != nil {
		h.Logger.WarnContext(ctx, "Error decoding invoice id", "details:", map[string]any{"Location": handler})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid invoice link", http.StatusText(http.StatusBadRequest))
	}
	decoded_id_str := string(decoded_bytes)

	if !utils.ConfirmHashedSignature(decoded_id_str, receivedSig) {
		h.Logger.WarnContext(ctx, "Signature verification failed", "details:", map[string]any{
			"Location":   handler,
			"invoice_id": decoded_id_str,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid signature token", http.StatusText(http.StatusBadRequest))
	}

	id, err := uuid.Parse(decoded_id_str)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid identifier format", err.Error())
	}

	invoice, err := h.DB.GetInvoiceById(ctx, id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		return utils.ErrorResponse(c, statusCode, "An error occurred", msg)
	}

	var allPolicies []map[string]any

	userPolicies, err := h.DB.GetUserPolicies(ctx, database.GetUserPoliciesParams{
		BusinessID: invoice.BusinessID,
		UserID:     invoice.UserID,
	})
	if err == nil {
		for _, p := range userPolicies {
			allPolicies = append(allPolicies, map[string]any{
				"id":          p.ID,
				"title":       p.Title,
				"description": p.Description,
				"category":    p.Category,
				"created_at":  p.CreatedAt,
				"updated_at":  p.UpdatedAt,
			})
		}
	}

	premium, err := h.DB.CheckPremiumStatus(ctx, invoice.UserID)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while checking user's premium status", "Details", map[string]any{
			"err":         err,
			"code":        statusCode,
			"message":     msg,
			"Location":    handler,
			"user_id":     invoice.UserID,
			"business_id": invoice.BusinessID,
		})

		return utils.ErrorResponse(c, statusCode, "An error occured", nil)
	}

	customPolicies := []database.CustomPolicy{}
	if premium == false {
		h.Logger.WarnContext(ctx, "An empty slice of custom params was returned to the user because they have no subscription", "Details", map[string]any{
			"Location":    handler,
			"user_id":     invoice.UserID,
			"business_id": invoice.BusinessID,
		})

		return utils.SuccessResponse(c, http.StatusOK, "Invoice fetched successfully", map[string]any{
			"invoice":  invoice,
			"policies": allPolicies,
		}, nil)
	}

	customPolicies, err = h.DB.GetCustomPoliciesByBusiness(ctx, database.GetCustomPoliciesByBusinessParams{
		BusinessID: invoice.BusinessID.Bytes,
		UserID:     invoice.UserID,
	})
	if err == nil {
		for _, cp := range customPolicies {
			allPolicies = append(allPolicies, map[string]any{
				"id":          cp.ID,
				"title":       cp.Title,
				"description": cp.Description,
				"category":    "Custom Policy",
				"created_at":  cp.CreatedAt,
				"updated_at":  cp.UpdatedAt,
			})
		}
	}

	return utils.SuccessResponse(c, http.StatusOK, "Invoice fetched successfully", map[string]any{
		"invoice":  invoice,
		"policies": allPolicies,
	}, nil)
}
