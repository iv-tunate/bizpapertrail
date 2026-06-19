package handlers

import (
	"context"

	"github.com/labstack/echo"
)

func (h *Handler) CreateInvoice(c echo.Context) error{
	handler := "CreateInvoice"
	ctx := context.Background()

	type JsonBody struct{
		
	}
}