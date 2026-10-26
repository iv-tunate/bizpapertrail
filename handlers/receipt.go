package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/models"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo"
)

func (h *Handler) GenerateReceipt(c echo.Context) error {
	handler := "GenerateReceipt"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	params := &models.GenerateReceiptRequest{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing receipt parameter(s). Check and try again", err)
	}

	if !h.canAccessInvoice(c, params.InvoiceID, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Invoice not found", http.StatusText(http.StatusNotFound))
	}

	tx, err := h.Pool.Begin(ctx)
	defer tx.Rollback(ctx)

	qtx := h.DB.WithTx(tx)

	var amount pgtype.Numeric
	if params.AmountPaid != nil {
		_ = amount.Scan(fmt.Sprintf("%.2f", *params.AmountPaid))
	}

	createdByName, _ := c.Get(utils.ActorNameKey).(string)

	receipt_id, err := qtx.CreateReceipt(ctx, database.CreateReceiptParams{
		InvoiceID:     params.InvoiceID,
		UserID:        user_id,
		CustomerName:  params.CustomerName,
		CustomerEmail: utils.SafeString(params.CustomerEmail),
		CustomerPhone: params.CustomerPhone,
		AmountPaid:    amount,
		PaymentMethod: params.PaymentMethod,
		Notes:         utils.SafeString(params.Notes),
		PaymentDate:   pgtype.Timestamptz{Time: params.PaymentDate, Valid: !params.PaymentDate.IsZero()},
		CreatedByName: createdByName,
	})

	if err != nil {
		statusCode, _ := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while saving receipt details", "Details:", map[string]any{
			"Error":    err,
			"Location": handler,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, "An internal server error occured", http.StatusText(http.StatusInternalServerError))
	}

	err = qtx.UpdateInvoiceReceiptGenerationStatusTrue(ctx, database.UpdateInvoiceReceiptGenerationStatusTrueParams{
		UserID: user_id,
		ID:     params.InvoiceID,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while updating invoice-receipt-generated-status", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"user_id":    user_id,
			"receipt_id": receipt_id,
			"invoice_id": params.InvoiceID,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR] An error occured while commiting the transaction on generate receipt",
			"Error Details", map[string]any{
				"Handler":    handler,
				"Error":      err,
				"user_id":    user_id,
				"receipt_id": receipt_id,
				"invoice_id": params.InvoiceID,
			})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An internal Server Error occued...Please try again", "Internal Server Error")
	}
	h.Logger.InfoContext(ctx, "Receipt Generated successfully",
		"Details", map[string]any{
			"Handler": handler,
			"user_id": user_id,
		})
	return utils.SuccessResponse(c, http.StatusCreated, "Operation Successful", nil, nil)
}

func (h *Handler) UpdateReceipt(c echo.Context) error {
	handler := "UpdateReceipt"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	receipt_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid receipt id", "Details", map[string]any{
			"Location":   handler,
			"UserId":     user_id,
			"receipt_id": receipt_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	params := &models.UpdateReceiptRequest{}

	if err := BindAndValidate(c, params); err != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing receipt parameter(s). Check and try again", err)
	}

	var amount pgtype.Numeric
	if params.AmountPaid != nil {
		_ = amount.Scan(fmt.Sprintf("%.2f", *params.AmountPaid))
	}

	if !h.managerCanAccessReceipt(c, receipt_id, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Receipt not found", http.StatusText(http.StatusNotFound))
	}

	createdByName, _ := c.Get(utils.ActorNameKey).(string)

	err = h.DB.UpdateReceipt(ctx, database.UpdateReceiptParams{
		ID:            receipt_id,
		UserID:        user_id,
		CustomerName:  params.CustomerName,
		CustomerEmail: utils.SafeString(params.CustomerEmail),
		CustomerPhone: params.CustomerPhone,
		PaymentMethod: params.PaymentMethod,
		Notes:         utils.SafeString(params.Notes),
		PaymentDate:   pgtype.Timestamptz{Time: params.PaymentDate, Valid: !params.PaymentDate.IsZero()},
		Column9:       createdByName,
	})

	if err != nil {
		statusCode, _ := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while updating receipt details", "Details:", map[string]any{
			"Error":    err,
			"Location": handler,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, "Internal server error", http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Receipt updated successfully",
		"Details", map[string]any{
			"Handler": handler,
			"user_id": user_id,
		})
	return utils.SuccessResponse(c, http.StatusCreated, "Operation Successful", nil, nil)
}

func (h *Handler) GetUserReceipts(c echo.Context) error {
	handler := "GetUserReceipts"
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

	receipts, err := h.DB.GetReceipts(ctx, database.GetReceiptsParams{
		UserID:          user_id,
		BusinessID:      pgtype.UUID{Bytes: bId, Valid: true},
		ReceiptIssuedAt: pgtype.Timestamptz{Time: params.CreatedAt, Valid: !params.CreatedAt.IsZero()},
	})

	if err != nil {
		statusCode, _ := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while fetching user receipts", "Details:", map[string]any{
			"Error":    err,
			"Location": handler,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, "An internal server error occured", http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "User receipts fetched successfully",
		"Details", map[string]any{
			"Handler":     handler,
			"user_id":     user_id,
			"business_id": bId,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", receipts, nil)
}

func (h *Handler) GetArchivedUserReceipts(c echo.Context) error {
	handler := "GetArchivedUserReceipts"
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

	receipts, err := h.DB.GetArchivedReceipts(ctx, database.GetArchivedReceiptsParams{
		UserID:          user_id,
		BusinessID:      pgtype.UUID{Bytes: bId, Valid: true},
		ReceiptIssuedAt: pgtype.Timestamptz{Time: params.CreatedAt, Valid: !params.CreatedAt.IsZero()},
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while fetching archived receipts", "Details:", map[string]any{
			"Error":    msg,
			"Location": handler,
			"user_id":  user_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}
	h.Logger.InfoContext(ctx, "Archived User receipts fetched successfully",
		"Details", map[string]any{
			"Handler":     handler,
			"user_id":     user_id,
			"business_id": bId,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", receipts, nil)
}

func (h *Handler) GetReceiptById(c echo.Context) error {
	handler := "GetReceiptById"
	ctx := c.Request().Context()

	receipt_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid receipt id", "Details", map[string]any{
			"Location":   handler,
			"receipt_id": receipt_id,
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

	if !h.managerCanAccessReceipt(c, receipt_id, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Receipt not found", http.StatusText(http.StatusNotFound))
	}

	receipt, err := h.DB.GetReceiptByID(ctx, database.GetReceiptByIDParams{
		ReceiptID: receipt_id,
		UserID:    user_id,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while Fetching receipt by Id", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"receipt_id": receipt_id,
			"user_id":    user_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Receipt fetched successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"receipt_id": receipt_id,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", receipt, nil)
}

func (h *Handler) DeleteReceipt(c echo.Context) error {
	handler := "DeleteReceipt"
	ctx := c.Request().Context()

	receipt_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid receipt id", "Details", map[string]any{
			"Location":   handler,
			"receipt_id": receipt_id,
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

	tx, err := h.Pool.Begin(ctx)
	defer tx.Rollback(ctx)

	qtx := h.DB.WithTx(tx)

	invoice_id, err := qtx.DeleteReceipt(ctx, database.DeleteReceiptParams{
		ID:     receipt_id,
		UserID: user_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while deleting receipt", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"receipt_id": receipt_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	err = qtx.UpdateInvoiceReceiptGenerationStatusFalse(ctx, database.UpdateInvoiceReceiptGenerationStatusFalseParams{
		ID:     invoice_id,
		UserID: user_id,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while updating invoice receipt generation status", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"receipt_id": receipt_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	if err := tx.Commit(ctx); err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while committing transaction", "Details:", map[string]any{
			"Error":    err.Error(),
			"Location": handler,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An error occured", err.Error())
	}
	h.Logger.InfoContext(ctx, "receipt deleted successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"receipt_id": receipt_id,
		})
	return utils.SuccessResponse(c, http.StatusOK, "Operation Successful", nil, nil)
}

func (h *Handler) ArchiveReceipt(c echo.Context) error {
	handler := "ArchiveReceipt"
	ctx := c.Request().Context()

	receipt_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid receipt id", "Details", map[string]any{
			"Location":   handler,
			"receipt_id": receipt_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "An error occured", err.Error())
	}
	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "An error occured", err.Error())
	}

	if !h.managerCanAccessReceipt(c, receipt_id, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Receipt not found", http.StatusText(http.StatusNotFound))
	}

	err = h.DB.ArchiveReceipt(ctx, database.ArchiveReceiptParams{
		ID:     receipt_id,
		UserID: user_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while archiving receipt", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"user_id":    user_id,
			"receipt_id": receipt_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Receipt archived successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"user_id":    user_id,
			"receipt_id": receipt_id,
		})
	return utils.SuccessResponse(c, http.StatusAccepted, "Operation Successful", nil, nil)
}

func (h *Handler) UnArchiveReceipt(c echo.Context) error {
	handler := "UnArchiveReceipt"
	ctx := c.Request().Context()

	receipt_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid receipt id", "Details", map[string]any{
			"Location":   handler,
			"receive_id": receipt_id,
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

	if !h.managerCanAccessReceipt(c, receipt_id, user_id) {
		return utils.ErrorResponse(c, http.StatusNotFound, "Receipt not found", http.StatusText(http.StatusNotFound))
	}

	err = h.DB.UnarchiveReceipt(ctx, database.UnarchiveReceiptParams{
		ID:     receipt_id,
		UserID: user_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while un-archiving receipt", "Details:", map[string]any{
			"Error":      msg,
			"Location":   handler,
			"user_id":    user_id,
			"receipt_id": receipt_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Receipt unarchived successfully",
		"Details", map[string]any{
			"Handler":    handler,
			"user_id":    user_id,
			"receipt_id": receipt_id,
		})
	return utils.SuccessResponse(c, http.StatusAccepted, "Operation Successful", nil, nil)
}
