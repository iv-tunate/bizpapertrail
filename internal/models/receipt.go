package models

import (
	"time"

	"github.com/google/uuid"
)

type GenerateReceiptRequest struct {
	InvoiceID     uuid.UUID     `json:"invoice_id" validate:"required"`
	CustomerName  string  		`json:"customer_name" validate:"required"`
	CustomerPhone string  		`json:"customer_phone" validate:"required"`
	CustomerEmail *string 		`json:"customer_email,omitempty" validate:"omitempty,email"`
	Notes         *string 		`json:"notes,omitempty"`
	AmountPaid    *float64  		`json:"amount" validate:"required"`
	PaymentMethod string 		`json:"payment_method" validate:"required"`
	PaymentDate   time.Time 	`json:"payment_date" validate:"required"`
}

type UpdateReceiptRequest struct {
	CustomerName  string  		`json:"customer_name" validate:"required"`
	CustomerPhone string  		`json:"customer_phone" validate:"required"`
	CustomerEmail *string 		`json:"customer_email,omitempty" validate:"omitempty,email"`
	Notes         *string 		`json:"notes,omitempty"`
	AmountPaid    *float64  		`json:"amount" validate:"required"`
	PaymentMethod string 		`json:"payment_method" validate:"required"`
	PaymentDate   time.Time 	`json:"payment_date" validate:"required"`
}