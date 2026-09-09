package handlers

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jellydator/ttlcache/v3"

	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/labstack/echo"
)

type CustomPolicyBody struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description" validate:"required"`
}

var customPolicyCacheKey = "CustomPolicy"

func (h *Handler) AddCustomPolicy(c echo.Context) error {
	handler := "AddCustomPolicy"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for user_id", "Details", map[string]any{
			"Location": handler,
			"UserID":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for user_id", err.Error())
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for business_id", "Details", map[string]any{
			"Location":   handler,
			"BusinessID": business_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for business_id", err.Error())
	}

	payload := new(CustomPolicyBody)
	if err := BindAndValidate(c, payload); err != nil {
		h.Logger.InfoContext(ctx, "Validation failed for request payload", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
			"Error":      err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
	}

	policy, err := h.DB.CreateCustomPolicy(ctx, database.CreateCustomPolicyParams{
		Title:       payload.Title,
		Description: payload.Description,
		UserID:      user_id,
		BusinessID:  business_id,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.InfoContext(ctx, "Failed to create custom policy", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
			"Error":      err.Error(),
			"StatusCode": statusCode,
			"Message":    msg,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create custom policy", err.Error())
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", customPolicyCacheKey, business_id, user_id)
	cache.CustomPolicyCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Custom policy created successfully", "Details", map[string]any{
		"Location":   handler,
		"UserID":     user_id,
		"BusinessID": business_id,
	})
	return utils.SuccessResponse(c, http.StatusCreated, "Custom policy created successfully", policy, nil)
}

func (h *Handler) GetCustomPolicies(c echo.Context) error {
	handler := "GetCustomPolicies"
	ctx := c.Request().Context()

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for business_id", "Details", map[string]any{
			"Location":   handler,
			"BusinessID": business_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for business_id", err.Error())
	}

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for user_id", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for user_id", err.Error())
	}

	premium, err := h.DB.CheckPremiumStatus(ctx, user_id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while checking user's premium status", "Details", map[string]any{
			"err":        err,
			"code":       statusCode,
			"message":    msg,
			"Location":   handler,
			"user_id":    user_id,
			"BusinessID": business_id,
		})

		return utils.ErrorResponse(c, statusCode, "An error occured", nil)
	}

	if premium == false {
		h.Logger.WarnContext(ctx, "An empty slice of custom policies was returned to the user because they have no subscription", "Details", map[string]any{
			"Location":   handler,
			"user_id":    user_id,
			"BusinessID": business_id,
		})
		return utils.SuccessResponse(c, 200, "Empty custom policies retrieved because you have no subscription", []database.CustomPolicy{}, nil)
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", customPolicyCacheKey, business_id, user_id)
	cachedPolicies := cache.CustomPolicyCache.Get(cacheKey)
	if cachedPolicies != nil && len(cachedPolicies.Value()) > 0 {
		h.Logger.InfoContext(ctx, "Returning cached custom policies", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
		})
		return utils.SuccessResponse(c, http.StatusOK, "Custom policies retrieved successfully", cachedPolicies.Value(), nil)
	}

	policies, err := h.DB.GetCustomPoliciesByBusiness(ctx, database.GetCustomPoliciesByBusinessParams{
		BusinessID: business_id,
		UserID:     user_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.InfoContext(ctx, "Failed to retrieve custom policies", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
			"Error":      err.Error(),
			"StatusCode": statusCode,
			"Message":    msg,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve custom policies", err.Error())
	}

	cache.CustomPolicyCache.Set(cacheKey, policies, ttlcache.DefaultTTL)

	h.Logger.InfoContext(ctx, "Custom policies retrieved successfully", "Details", map[string]any{
		"Location":   handler,
		"UserID":     user_id,
		"BusinessID": business_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Custom policies retrieved successfully", policies, nil)
}

func (h *Handler) DeleteCustomPolicy(c echo.Context) error {
	handler := "DeleteCustomPolicy"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for user_id", "Details", map[string]any{
			"Location": handler,
			"UserID":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for user_id", 400)
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for business_id", "Details", map[string]any{
			"Location":   handler,
			"BusinessID": business_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for business_id", 400)
	}

	policy_id, err := uuid.Parse(c.QueryParam("policy_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for policy_id", "Details", map[string]any{
			"Location": handler,
			"PolicyID": policy_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for policy_id", 400)
	}

	err = h.DB.DeleteCustomPolicy(ctx, database.DeleteCustomPolicyParams{
		ID:         policy_id,
		UserID:     user_id,
		BusinessID: business_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.InfoContext(ctx, "Failed to delete custom policy", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
			"PolicyID":   policy_id,
			"Error":      err.Error(),
			"StatusCode": statusCode,
			"Message":    msg,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete custom policy", "Internal server error")
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", customPolicyCacheKey, business_id, user_id)
	cache.CustomPolicyCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Custom policy deleted successfully", "Details", map[string]any{
		"Location":   handler,
		"UserID":     user_id,
		"BusinessID": business_id,
		"PolicyID":   policy_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Custom policy deleted successfully", nil, nil)
}

func (h *Handler) GetCustomPolicyById(c echo.Context) error {
	handler := "GetCustomPolicyById"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for user_id", "Details", map[string]any{
			"Location": handler,
			"UserID":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for user_id", 400)
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for business_id", "Details", map[string]any{
			"Location":   handler,
			"BusinessID": business_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for business_id", 400)
	}

	policy_id, err := uuid.Parse(c.QueryParam("policy_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for policy_id", "Details", map[string]any{
			"Location": handler,
			"PolicyID": policy_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for policy_id", 400)
	}

	policy, err := h.DB.GetCustomPolicyById(ctx, database.GetCustomPolicyByIdParams{
		ID:         policy_id,
		UserID:     user_id,
		BusinessID: business_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.InfoContext(ctx, "Failed to retrieve custom policy by ID", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
			"PolicyID":   policy_id,
			"Error":      err.Error(),
			"StatusCode": statusCode,
			"Message":    msg,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve custom policy by ID", "Internal server error")
	}

	h.Logger.InfoContext(ctx, "Custom policy retrieved successfully by ID", "Details", map[string]any{
		"Location":   handler,
		"UserID":     user_id,
		"BusinessID": business_id,
		"PolicyID":   policy_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Custom policy retrieved successfully by ID", policy, nil)
}

func (h *Handler) UpdateCustomPolicy(c echo.Context) error {
	handler := "UpdateCustomPolicy"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for user_id", "Details", map[string]any{
			"Location": handler,
			"UserID":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for user_id", 400)
	}

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for business_id", "Details", map[string]any{
			"Location":   handler,
			"BusinessID": business_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for business_id", 400)
	}

	policy_id, err := uuid.Parse(c.QueryParam("policy_id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for policy_id", "Details", map[string]any{
			"Location": handler,
			"PolicyID": policy_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for policy_id", 400)
	}

	payload := new(CustomPolicyBody)
	if err := BindAndValidate(c, payload); err != nil {
		h.Logger.InfoContext(ctx, "Validation failed for request payload", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
			"PolicyID":   policy_id,
			"Error":      err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err.Error())
	}

	policy, err := h.DB.UpdateCustomPolicy(ctx, database.UpdateCustomPolicyParams{
		ID:         policy_id,
		UserID:     user_id,
		BusinessID: business_id,
		Column3:    payload.Title,
		Column4:    payload.Description,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.InfoContext(ctx, "Failed to update custom policy", "Details", map[string]any{
			"Location":   handler,
			"UserID":     user_id,
			"BusinessID": business_id,
			"PolicyID":   policy_id,
			"Error":      err.Error(),
			"StatusCode": statusCode,
			"Message":    msg,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update custom policy", "Internal server error")
	}

	h.Logger.InfoContext(ctx, "Custom policy updated successfully", "Details", map[string]any{
		"Location":   handler,
		"UserID":     user_id,
		"BusinessID": business_id,
		"PolicyID":   policy_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Custom policy updated successfully", policy, nil)
}
