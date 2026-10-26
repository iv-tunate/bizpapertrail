package handlers

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

func (h *Handler) AddBusinessAccount(c echo.Context) error {
	ctx := c.Request().Context()
	handler := "AddBusinessAccount"

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   userId,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	premium, err := h.DB.CheckPremiumStatus(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while checking premium status", "Details", map[string]any{
			"err":     err.Error(),
			"code":    statusCode,
			"message": msg,
			"handler": handler,
			"user_id": userId,
		})
		return utils.ErrorResponse(c, statusCode, "An error occured", err.Error())
	}

	if premium == false {
		h.Logger.InfoContext(ctx, "User without premium subscription tried to access")
		return utils.ErrorResponse(c, 403, "Upgrade to premium to access this resource", http.StatusText(403))
	}

	businesses, err := h.DB.GetUserBusinesses(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while retrieving user businessess", "Details", map[string]any{
			"err":     err,
			"code":    statusCode,
			"message": msg,
			"handler": handler,
			"user_id": userId,
		})
		return utils.ErrorResponse(c, statusCode, "An error occured while fetching business(es)", err.Error())
	}

	if len(businesses) >= 3 {
		h.Logger.WarnContext(ctx, "User with 3 business accounts tried to add another account", "Details", map[string]any{
			"location": handler,
			"user_id":  userId,
		})
		return utils.ErrorResponse(c, 400, "You can't add more than 3 business accounts", http.StatusText(http.StatusBadRequest))
	}

	type BusinessAccountRequest struct {
		BusinessName string `json:"business_name" validate:"required"`
	}

	reqBody := &BusinessAccountRequest{}
	if err := BindAndValidate(c, reqBody); err != nil {
		h.Logger.ErrorContext(ctx, "bind failed", "error", err, "Handler:", handler)
		return utils.ErrorResponse(c, http.StatusBadRequest, "An Error occured", http.StatusBadRequest)
	}

	err = h.DB.AddBusinessAccount(ctx, database.AddBusinessAccountParams{
		UserID:       userId,
		BusinessName: reqBody.BusinessName,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "failed to add business account", "error", err, "Handler:", handler)
		return utils.ErrorResponse(c, statusCode, msg, map[string]any{
			"message": msg,
			"error":   err,
			"handler": handler,
			"user_id": userId,
		})
	}

	h.Logger.InfoContext(ctx, "Business account added successfully", "Details", map[string]any{
		"Location":     handler,
		"UserId":       userId,
		"BusinessName": reqBody.BusinessName,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Business account added successfully", 200, nil)
}

func (h *Handler) GetUserBusinesses(c echo.Context) error {
	handler := "GetUserBusinesses"
	ctx := c.Request().Context()

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   userId,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	if utils.IsManager(c) {
		managerID, err := uuid.Parse(c.Get(utils.ActorIdKey).(string))
		if err != nil {
			return utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid or Expired Token", nil)
		}
		assigned, err := h.DB.GetManagerBusinesses(ctx, managerID)
		if err != nil {
			statusCode, msg := utils.ParseDbError(err)
			return utils.ErrorResponse(c, statusCode, msg, "An error occured while fetching business(es)")
		}
		return utils.SuccessResponse(c, 200, "Business account retrieved successfully", assigned, nil)
	}

	premium, err := h.DB.CheckPremiumStatus(ctx, userId)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while checking user's premium status", "Details", map[string]any{
			"err":     err,
			"code":    statusCode,
			"message": msg,
			"handler": handler,
			"user_id": userId,
		})

		return utils.ErrorResponse(c, statusCode, "An error occured", nil)
	}
	businesses, err := h.DB.GetUserBusinesses(ctx, userId)

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while retrieving user businessess", "Details", map[string]any{
			"err":     err,
			"code":    statusCode,
			"message": msg,
			"handler": handler,
			"user_id": userId,
		})

		return utils.ErrorResponse(c, statusCode, "An error occured while fetching business(es)", err.Error())
	}

	if !premium {
		h.Logger.WarnContext(ctx, "Only one business account was loaded for user because they have no subscription", "Details", map[string]any{
			"Location": handler,
			"user_id":  userId,
		})
		if len(businesses) > 0 {
			return utils.SuccessResponse(c, 200, "Business account retrieved successfully", businesses[:1], nil)
		}
		return utils.SuccessResponse(c, 200, "Business account retrieved successfully", businesses, nil)
	}

	return utils.SuccessResponse(c, 200, "Business accounts retrieved successfully", businesses, nil)
}

func (h *Handler) GetBusinessAccount(c echo.Context) error {
	handler := "GetUserBusinesses"
	ctx := c.Request().Context()

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   userId,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}

	business, err := h.DB.GetBusinessDetail(ctx, database.GetBusinessDetailParams{
		ID:     business_id,
		UserID: userId,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while retrieving user business", "Details", map[string]any{
			"err":     err,
			"code":    statusCode,
			"message": msg,
			"handler": handler,
			"user_id": userId,
		})
		return utils.ErrorResponse(c, statusCode, msg, "An error occured")
	}

	return utils.SuccessResponse(c, 200, "Operation Successful", business, nil)
}

func (h *Handler) UpdateBusinessAccount(c echo.Context) error {
	handler := "UpdateBusinessAccount"
	ctx := c.Request().Context()

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   userId,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}

	type BusinessAccountRequest struct {
		BusinessName string `json:"business_name" validate:"required"`
		Logo         string `json:"logo_url"`
	}

	reqBody := &BusinessAccountRequest{}

	if err := BindAndValidate(c, reqBody); err != nil {
		h.Logger.ErrorContext(ctx, "bind failed", "error", err, "Handler:", handler)
		return utils.ErrorResponse(c, http.StatusBadRequest, "An Error occured", http.StatusBadRequest)
	}
	_, err = h.DB.UpdateBusinessAccount(ctx, database.UpdateBusinessAccountParams{
		BusinessID:           business_id,
		UserID:       userId,
		BusinessName: reqBody.BusinessName,
		LogoUrl:         reqBody.Logo,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while updating user business account", "Details", map[string]any{
			"err":     err,
			"code":    statusCode,
			"message": msg,
			"handler": handler,
			"user_id": userId,
		})
		return utils.ErrorResponse(c, statusCode, msg, "An error occured")
	}

	h.Logger.InfoContext(ctx, "User business account updated successfully", "Details:", map[string]any{
		"business_id": business_id,
		"user_id":     userId,
	})
	return utils.SuccessResponse(c, 200, "Operation Successful", nil, nil)
}

func (h *Handler) DeleteBusinessAccount(c echo.Context) error {
	handler := "UpdateBusinessAccount"
	ctx := c.Request().Context()

	userId, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   userId,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "[ERROR]: Failed to parse business id", "handler", handler, "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID format", nil)
	}

	err = h.DB.DeleteBusinessAccount(ctx, database.DeleteBusinessAccountParams{
		ID:     business_id,
		UserID: userId,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while deleting business account", "Details", map[string]any{
			"err":         err,
			"code":        statusCode,
			"message":     msg,
			"handler":     handler,
			"user_id":     userId,
			"business_id": business_id,
		})
		return utils.ErrorResponse(c, statusCode, msg, "An error occured")
	}

	h.Logger.InfoContext(ctx, "Business account successfully deleted", "Detail:", map[string]any{
		"user_id":             userId,
		"business_id_deleted": business_id,
		"handler":             handler,
	})
	return utils.SuccessResponse(c, 200, "Operation successful", nil, nil)
}
