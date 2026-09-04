package handlers

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo"
)

func (h *Handler) GetUserPolicies(c echo.Context) error {
	handler := "GetUserPolicies"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid user id", "Details", map[string]any{
			"Location": handler,
			"UserId":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "and error occured", err.Error())
	}

	business_id_str := c.QueryParam("business_id")
	business_id, err := uuid.Parse(business_id_str)
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid business id", "Details", map[string]any{
			"Location":   handler,
			"BusinessId": business_id_str,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "invalid business id", err.Error())
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", policiesCacheKey, user_id, business_id)

	items := cache.PoliciesCache.Get(cacheKey)
	if items != nil {
		h.Logger.InfoContext(ctx, "Policies retrieved successfully from cache", "Handler:", handler)
		return utils.SuccessResponse(c, http.StatusOK, "Policies retrieved Successfully", items.Value(), nil)
	}

	policies, err := h.DB.GetUserPolicies(ctx, database.GetUserPoliciesParams{
		UserID:     user_id,
		BusinessID: pgtype.UUID{Bytes: business_id, Valid: true},
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred:", "Error:", msg, "Location:", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "User Policies Fetched successfully", "Location:", handler, "UserID:", user_id)
	return utils.SuccessResponse(c, http.StatusOK, "Operation successful", policies, nil)
}

func (h *Handler) RemovePolicy(c echo.Context) error {
	handler := "RemovePolicy"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))

	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for user_id", "Details", map[string]any{
			"Location": handler,
			"UserID":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for user_id", err.Error())
	}
	policy_id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid formart for policy_id", "Details", map[string]any{
			"Location": handler,
			"PolicyID": policy_id,
			"UserID":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for policy_id", err.Error())
	}

	business_id_str := c.QueryParam("business_id")
	business_id, err := uuid.Parse(business_id_str)
	if err != nil {
		h.Logger.InfoContext(ctx, "unable to parse invalid business id", "Details", map[string]any{
			"Location":   handler,
			"BusinessId": business_id_str,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "invalid business id", err.Error())
	}

	err = h.DB.RemoveUserPolicy(ctx, database.RemoveUserPolicyParams{
		UserID:     user_id,
		BusinessID: pgtype.UUID{Bytes: business_id, Valid: true},
		PolicyID:   policy_id,
	})

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred:", "Error:", msg, "Location:", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cacheKey := fmt.Sprintf("%s:%s:%s", policiesCacheKey, user_id, business_id)
	cache.PoliciesCache.Delete(cacheKey)
	h.Logger.InfoContext(ctx, "Policy removed from user policies successfully", "Location:", handler, "Details", map[string]any{
		"UserID":     user_id,
		"BusinessID": business_id,
		"PolicyID":   policy_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Operation successful", nil, nil)
}

func (h *Handler) AddUserPolicies(c echo.Context) error {
	handler := "AddUserPolicies"
	ctx := c.Request().Context()

	user_id, err := uuid.Parse(c.Get(utils.UserIdKey).(string))

	if err != nil {
		h.Logger.InfoContext(ctx, "Invalid uuid format for user_id", "Details", map[string]any{
			"Location": handler,
			"UserID":   user_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for user_id", err.Error())
	}

	type payload struct {
		Policies   []uuid.UUID `json:"user_policies" validate:"required,dive"`
		BusinessID string      `json:"business_id" validate:"required"`
	}

	params := &payload{}

	if validationErrors := BindAndValidate(c, params); validationErrors != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": validationErrors,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid Json body.", validationErrors)
	}

	bId, err := uuid.Parse(params.BusinessID)
	if err != nil {
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business_id", err.Error())
	}

	batchPolicyIDs := make([]database.AddUserPoliciesParams, len(params.Policies))

	for i, p := range params.Policies {
		batchPolicyIDs[i] = database.AddUserPoliciesParams{
			UserID:     user_id,
			BusinessID: pgtype.UUID{Bytes: bId, Valid: true},
			PolicyID:   p,
		}
	}

	count, err := h.DB.AddUserPolicies(ctx, batchPolicyIDs)

	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "Error:", msg, "Handler:", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}
	cacheKey := fmt.Sprintf("%s:%s:%s", policiesCacheKey, user_id, bId)
	cache.PoliciesCache.Delete(cacheKey)
	h.Logger.InfoContext(ctx, "Policies added to user policies successfully", "Location:", handler, "Details", map[string]any{
		"UserID":     user_id,
		"BusinessID": bId,
		"Rows Added": count,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Operation successful", nil, nil)
}
