package bgworker

import (
	"context"
	"time"

	"github.com/iv-tunate/bizpapertrail/handlers"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
)

func StartBackgroundJob(h *handlers.Handler) {
	go func() {
		ticker := time.NewTicker(168 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			ctx := context.Background()
			tx, err := h.Pool.Begin(ctx)
			if err != nil {
				h.Logger.ErrorContext(ctx, "Background worker: failed to start transaction: %v", "err", err)
				continue
			}

			qtx := h.DB.WithTx(tx)

			err = qtx.ArchiveOldInvoicesBG(ctx)
			if err != nil{
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"db_error": msg, 
					"Location": "ArchiveOldInvoices",
					"Status Code": statusCode,
				})
				continue
			}

			err = qtx.DeleteOldReceipts(ctx)
			if err != nil{
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"db_error": msg, 
					"Location": "DeleteOldItems",
					"Status Code": statusCode,
				})
				continue
			}

			err = qtx.DeleteOldInvoicesBG(ctx)
			if err != nil{
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"Error": msg, 
					"Location": "DeleteOldInvoicesBG",
					"Status Code": statusCode,
				})
				continue
			}

			if err := tx.Commit(ctx); err != nil{
					h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					 "Error": "An error occured while commiting the transaction",
					"Location": "DeleteOldItems",
				})
			}else{
				h.Logger.InfoContext(ctx, "Old invoices and receipts archived and/or deleted successfully")
			}
		}
	}()
}