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
                h.Logger.ErrorContext(ctx, "Background worker: failed to start transaction: %v", "err", err)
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
            invoice, err := h.DB.GetDueInvoicesLink(dbCtx)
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

            invoices, err := h.DB.GetInvoiceLinksDueOneDay(dbCtx)
            if err != nil {
                statusCode, msg := utils.ParseDbError(err)
                h.Logger.ErrorContext(ctx, "An error occured while fetching links to invoice due in one day", "Details", map[string]any{
                    "db_error":    msg, 
                    "Location":    "GetInvoiceLinksDueOneDay",
                    "Status Code": statusCode,
                })
            } else {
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

        h.Logger.InfoContext(ctx, "Running initial daily invoice check on startup...")
        runReminderJob()
        for range ticker.C {
            h.Logger.InfoContext(ctx, "Running scheduled daily invoice check...")
            runReminderJob()
        }
    }()

    go func(){
        ticker := time.NewTicker(24 * time.Hour)
        defer ticker.Stop()

        dbCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
        defer cancel()
        runSubCleanUpJob := func(){

            err := h.DB.ExpireUserSubscriptions(dbCtx)
            if err != nil {
                statusCode, msg := utils.ParseDbError(err)
                h.Logger.ErrorContext(ctx, "An error occured:", "Details", map[string]any{
                    "db_error":    msg, 
                    "ERROR": err,
                    "Location":    "ExpireUserSubscriptions",
                    "Status Code": statusCode,
                })
            }
            
            h.Logger.InfoContext(ctx, "Subscription cleanup completed successfully")
        }

        h.Logger.InfoContext(ctx, "Running daily subscription cleanup...")
        runSubCleanUpJob()

        for range ticker.C{
            h.Logger.InfoContext(ctx, "Running daily subscription cleanup...")
            runSubCleanUpJob()
        }
    }()
}