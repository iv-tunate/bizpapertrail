package models

import (
	"time"

	"github.com/google/uuid"
)

type InvoiceItemInput struct {
	Name      string   `json:"name" validate:"required"`
	Quantity  *float64 `json:"quantity" validate:"required,gt=0"`
	Unit      string   `json:"unit" validate:"required"`
	UnitPrice *float64 `json:"unit_price" validate:"required,gte=0"`
	Currency  string   `json:"currency" validate:"required"`
	Total     *float64 `json:"total" validate:"required,gte=0"`
}

type CreateInvoiceRequest struct {
	BusinessID      uuid.UUID         `json:"business_id" validate:"required"`
	CustomerName    string             `json:"customer_name" validate:"required"`
	CustomerPhone   string             `json:"customer_phone" validate:"required"`
	CustomerEmail   *string            `json:"customer_email,omitempty" validate:"omitempty,email"`
	DeliveryAddress *string            `json:"delivery_address,omitempty"`
	PoNumber        *string            `json:"po_number,omitempty"`
	DueDate         *time.Time         `json:"due_date,omitempty"`
	Discount        *float64           `json:"discount,omitempty" validate:"omitempty,gte=0"`
	Tax             *float64           `json:"tax,omitempty" validate:"omitempty,gte=0"`
	Notes           *string            `json:"notes,omitempty"`
	Status          *string            `json:"status,omitempty"`
	TemplateKey     string             `json:"template_key,omitempty" validate:"omitempty,max=40"`
	Items           []InvoiceItemInput `json:"items" validate:"required,min=1,dive"`
}

type UpdateInvoiceRequest struct {
	BusinessID      uuid.UUID          `json:"business_id" validate:"required"`
	CustomerName    string             `json:"customer_name" validate:"required"`
	CustomerPhone   string             `json:"customer_phone" validate:"required"`
	CustomerEmail   *string            `json:"customer_email,omitempty" validate:"omitempty,email"`
	DeliveryAddress *string            `json:"delivery_address,omitempty"`
	PoNumber        *string            `json:"po_number,omitempty"`
	DueDate         *time.Time         `json:"due_date,omitempty"`
	Discount        *float64           `json:"discount,omitempty" validate:"omitempty,gte=0"`
	Tax             *float64           `json:"tax,omitempty" validate:"omitempty,gte=0"`
	Notes           *string            `json:"notes,omitempty"`
	Status          *string            `json:"status,omitempty"`
	TemplateKey     string             `json:"template_key,omitempty" validate:"omitempty,max=40"`
	Items           []InvoiceItemInput `json:"items" validate:"required,min=1,dive"`
	Currency        string             `json:"currency" validate:"required"`
}
