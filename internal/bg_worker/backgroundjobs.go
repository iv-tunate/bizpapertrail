package bgworker

import (
	"context"
	"time"

	"github.com/iv-tunate/bizpapertrail/handlers"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
)

func StartBackgroundJob(h *handlers.Handler, ctx context.Context) {
	go func() {
		ticker := time.NewTicker(168 * time.Hour)
		defer ticker.Stop()

		cleanupJob := func() {
			dbCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()

			tx, err := h.Pool.Begin(dbCtx)
			if err != nil {
				h.Logger.ErrorContext(ctx, "Background worker: failed to start transaction for background jobs: %v", "err", err)
				return
			}

			qtx := h.DB.WithTx(tx)

			err = qtx.ArchiveOldInvoicesBG(dbCtx)
			if err != nil {
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"db_error":    msg,
					"Location":    "ArchiveOldInvoices",
					"Status Code": statusCode,
				})
			}

			err = qtx.DeleteOldReceipts(dbCtx)
			if err != nil {
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"db_error":    msg,
					"Location":    "DeleteOldItems",
					"Status Code": statusCode,
				})
			}

			err = qtx.DeleteOldInvoicesBG(dbCtx)
			if err != nil {
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"Error":       msg,
					"Location":    "DeleteOldInvoicesBG",
					"Status Code": statusCode,
				})
			}

			if err := tx.Commit(ctx); err != nil {
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"Error":    "An error occured while commiting the transaction",
					"Location": "DeleteOldInvoicesAndReceipts",
				})
			} else {
				h.Logger.InfoContext(ctx, "Old invoices and receipts archived and/or deleted successfully")
			}
		}

		h.Logger.InfoContext(context.Background(), "Running initial invoice and receipt cleanup on startup...")
		cleanupJob()
		for range ticker.C {
			h.Logger.InfoContext(context.Background(), "Running scheduled invoice and receipt cleanup...")
			cleanupJob()
		}
	}()

	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()

		runReminderJob := func() {

			dbCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()

			sentInvoices := make(map[string]bool)

			invoice, err := h.DB.GetDueInvoicesLink(dbCtx)
			if err != nil {
				h.Logger.ErrorContext(ctx, "An error occured while fetching links to due invoices", "Details", map[string]any{
					"Location":    "GetDueInvoicesLinks",
					"db_error":    err.Error(),
					"Status Code": 500,
				})
			} else {
				for _, item := range invoice {
					if sentInvoices[item.InvoiceID.String()] {
						continue
					}
					emailContent := mailer.InvoiceDueDateReminder(item.CustomerName, item.InvoiceNumber,
						item.DueDate, item.Total, item.BusinessName, item.InvoiceLink)
					err := h.Mailer.SendMailWithBrevo(ctx, item.CustomerEmail,
						item.CustomerName, "Invoice Due Date Reminder", emailContent)
					if err != nil {
						h.Logger.ErrorContext(ctx, "An error occured while sending an invoice due date reminder mail",
							"Error Details", map[string]any{
								"Location":      "GetDueInvoiceLinks",
								"Error":         err,
								"Business Name": item.BusinessName,
								"TO":            item.CustomerEmail,
							},
						)
						continue
					}
					sentInvoices[item.InvoiceID.String()] = true
					h.Logger.InfoContext(ctx, "Reminder mails successfully sent to users", "Details:", map[string]any{
						"Location":      "GetDueInvoiceLinks",
						"Business Name": item.BusinessName,
						"TO":            item.CustomerEmail,
						"Customer Name": item.CustomerName,
					})
				}
			}

			invoices, err := h.DB.GetInvoiceLinksDueOneDay(dbCtx)
			if err != nil {
				statusCode, _ := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured while fetching links to invoice due in one day", "Details", map[string]any{
					"db_error":    err,
					"Location":    "GetInvoiceLinksDueOneDay",
					"Status Code": statusCode,
				})
			} else {
				for _, item := range invoices {
					if sentInvoices[item.InvoiceID.String()] {
						continue
					}
					emailContent := mailer.InvoiceDueDateReminder(item.CustomerName, item.InvoiceNumber,
						item.DueDate, item.Total, item.BusinessName, item.InvoiceLink)
					err := h.Mailer.SendMailWithBrevo(ctx, item.CustomerEmail,
						item.CustomerName, "Invoice Due Date Reminder", emailContent)
					if err != nil {
						h.Logger.ErrorContext(ctx, "An error occured while sending an invoice due date reminder mail",
							"Error Details", map[string]any{
								"Location":      "GetInvoiceLinksDueOneDay",
								"Error":         err,
								"Business Name": item.BusinessName,
								"TO":            item.CustomerEmail,
							},
						)
						continue
					}
					sentInvoices[item.InvoiceID.String()] = true
					h.Logger.InfoContext(ctx, "Reminder mails successfully sent to users", "Details:", map[string]any{
						"Location":      "GetInvoiceLinksDueOneDay",
						"Business Name": item.BusinessName,
						"TO":            item.CustomerEmail,
						"Customer Name": item.CustomerName,
					})
				}
			}
		}

		h.Logger.InfoContext(ctx, "Running initial daily invoice check on startup...")
		runReminderJob()
		for range ticker.C {
			h.Logger.InfoContext(ctx, "Running scheduled daily invoice check...")
			runReminderJob()
		}
	}()

	// Expire subscriptions and free trials. Every minute, and once on startup so a restart never leaves
	// anything overdue. Each run gets its own timeout (a context made once outside the loop would be
	// dead after its first 15 seconds). Access itself never waits for this job: every premium check
	// compares period_end with NOW(), the job just keeps the stored status and flag in step.
	go func() {
		ticker := time.NewTicker(60 * time.Minute)
		defer ticker.Stop()

		runSubCleanUpJob := func() {
			dbCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()

			if err := h.DB.ExpireUserSubscriptions(dbCtx); err != nil {
				statusCode, msg := utils.ParseDbError(err)
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"db_error":    msg,
					"ERROR":       err,
					"Location":    "ExpireUserSubscriptions",
					"Status Code": statusCode,
				})
			}

			if err := h.DB.SyncPremiumFlags(dbCtx); err != nil {
				h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
					"ERROR":    err,
					"Location": "SyncPremiumFlags",
				})
			}
		}

		runSubCleanUpJob()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runSubCleanUpJob()
			}
		}
	}()
}
