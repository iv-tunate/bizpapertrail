package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/models"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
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

	params := &models.CreateInvoiceRequest{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing invoice parameter(s). Check and try again", err)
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
	business_cachekey := fmt.Sprintf("User::%v::business_name", user_id)

	var business string
	businessName := cache.StringCache.Get(business_cachekey)
	if businessName == nil || businessName.Value() == "" {

		businessName, err := qtx.GetBusinessName(ctx, user_id)
		if err != nil {
			h.Logger.ErrorContext(ctx, "[ERROR] Failed to get business name", "Error", err, "Handler:", handler)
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
	invoice_id, err := qtx.CreateInvoice(ctx, database.CreateInvoiceParams{
		UserID:          user_id,
		InvoiceNumber:   invoice_num,
		BusinessName:    business,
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

	invoice, err := qtx.UpdateInvoice(ctx, database.UpdateInvoiceParams{
		ID:              invoice_id,
		UserID:          user_id,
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

	// err = qtx.UpdateInvoiceReceiptGenerationStatusFalse(ctx, database.UpdateInvoiceReceiptGenerationStatusFalseParams{
	// 	ID: invoice.ID,
	// 	UserID: user_id,
	// })

	// if err != nil {
	// 	statusCode, msg := utils.ParseDbError(err)
	// 	h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while updating invoice receipt generation status", "Details:", map[string]any{
	// 		"Error": msg,
	// 		"Location": handler,
	// 		"user_id": user_id,
	// 		"invoice_id": invoice_id,
	// 		"BusinessName": invoice.BusinessName,
	// 	})
	// 	return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	// }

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
		CreatedAt time.Time `query:"created_at"`
	}

	params := &queryParams{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing query params. Check and try again", err)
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
		UserID:    user_id,
		CreatedAt: pgtype.Timestamptz{Time: params.CreatedAt, Valid: !params.CreatedAt.IsZero()},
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
		CreatedAt time.Time `query:"created_at"`
	}

	params := &queryParams{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing query params. Check and try again", err)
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
		UserID:    user_id,
		CreatedAt: pgtype.Timestamptz{Time: params.CreatedAt, Valid: !params.CreatedAt.IsZero()},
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
