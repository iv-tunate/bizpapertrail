package bgworker

import (
	"context"
	"time"

	"github.com/iv-tunate/bizpapertrail/handlers"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/iv-tunate/bizpapertrail/internal/utils/mailer"
)

func StartBackgroundJob(h *handlers.Handler) {
    go func() {
        ticker := time.NewTicker(168 * time.Hour)
        defer ticker.Stop()

        cleanupJob := func() {
            ctx := context.Background()
            tx, err := h.Pool.Begin(ctx)
            if err != nil {
                h.Logger.ErrorContext(ctx, "Background worker: failed to start transaction: %v", "err", err)
            }

            qtx := h.DB.WithTx(tx)

            err = qtx.ArchiveOldInvoicesBG(ctx)
            if err != nil {
                statusCode, msg := utils.ParseDbError(err)
                h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
                    "db_error":    msg, 
                    "Location":    "ArchiveOldInvoices",
                    "Status Code": statusCode,
                })
            }

            err = qtx.DeleteOldReceipts(ctx)
            if err != nil {
                statusCode, msg := utils.ParseDbError(err)
                h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
                    "db_error":    msg, 
                    "Location":    "DeleteOldItems",
                    "Status Code": statusCode,
                })
            }

            err = qtx.DeleteOldInvoicesBG(ctx)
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
            ctx := context.Background()
            
            invoice, err := h.DB.GetDueInvoicesLink(ctx)
            if err != nil {
                statusCode, msg := utils.ParseDbError(err)
                h.Logger.ErrorContext(ctx, "An error occured while fetching links to due invoices", "Details", map[string]any{
                    "db_error":    msg, 
                    "Location":    "GetDueInvoicesLinks",
                    "Status Code": statusCode,
                })
            } else {
                for _, item := range invoice {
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
                    h.Logger.InfoContext(ctx, "Reminder mails successfully sent to users", "Details:", map[string]any{
                        "Location":      "GetInvoiceLinksDueOneDay",
                        "Business Name": item.BusinessName,
                        "TO":            item.CustomerEmail,
                        "Customer Name": item.CustomerName,
                    })
                }
            }

            invoices, err := h.DB.GetInvoiceLinksDueOneDay(ctx)
            if err != nil {
                statusCode, msg := utils.ParseDbError(err)
                h.Logger.ErrorContext(ctx, "An error occured while fetching links to invoice due in one day", "Details", map[string]any{
                    "db_error":    msg, 
                    "Location":    "GetInvoiceLinksDueOneDay",
                    "Status Code": statusCode,
                })
            } else {
                // Wrapped this second loop in an else block as well for consistency and safety
                for _, item := range invoices {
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
                    h.Logger.InfoContext(ctx, "Reminder mails successfully sent to users", "Details:", map[string]any{
                        "Location":      "GetInvoiceLinksDueOneDay",
                        "Business Name": item.BusinessName,
                        "TO":            item.CustomerEmail,
                        "Customer Name": item.CustomerName,
                    })
                }
            }
        }

        h.Logger.InfoContext(context.Background(), "Running initial daily invoice check on startup...")
        runReminderJob()
        for range ticker.C {
            h.Logger.InfoContext(context.Background(), "Running scheduled daily invoice check...")
            runReminderJob()
        }
    }()
}