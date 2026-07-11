package handlers

import (
	"net/http"

	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

func (h *Handler) GetPlans(e echo.Context) error{
	handler := "GetPlans"
	ctx := e.Request().Context()
	plans, err := h.DB.GetPlans(ctx)

	if err != nil {
		statusCode, _ := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred while trying to fetch pricing plans:", "Error:", err, "Location:", handler)
		return utils.ErrorResponse(e, statusCode, "An error occured while trying to fetch pricing plans", http.StatusText(statusCode))
	}

	return utils.SuccessResponse(e, http.StatusOK, "Operation Successful", plans, nil)
}