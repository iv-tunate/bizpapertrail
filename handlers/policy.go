package handlers

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jellydator/ttlcache/v3"
	"github.com/labstack/echo"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var policiesCacheKey = "Policies"

func (h *Handler) AddPolicies(c echo.Context) error{
	handler := "AddPolicies"
	type jsonBody struct {
		Title       string `json:"title" validate:"required"`
		Description string `json:"description" validate:"required"`
		Category    string `json:"category" validate:"required"`
	}

	type validationStruct struct {
		Policies []jsonBody `json:"policies" validate:"required,min=1,dive"`
	}
	var payload validationStruct

	ctx := c.Request().Context()

	if validationErrors := BindAndValidate(c, &payload); validationErrors != nil {
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Handler":  handler,
			"Error(s)": validationErrors,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing policy parameter(s). Check and try again", validationErrors)
	}
	batchParams := make([]database.AddPoliciesParams, len(payload.Policies))
	caser := cases.Title(language.English, cases.NoLower)

	for i, p := range payload.Policies {
		batchParams[i] = database.AddPoliciesParams{
			Title:       caser.String(p.Title),
			Description: p.Description,
			Category:    p.Category,
		}
	}
	count, err := h.DB.AddPolicies(ctx, batchParams)

	if err != nil{
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "Error:", msg, "Handler:", handler)
		return  utils.ErrorResponse(c, statusCode, msg,  http.StatusText(statusCode))
	}

	cache.PoliciesCache.DeleteAll()
	h.Logger.InfoContext(ctx, "Policies added successfully", "Rows Added:", count, "Handler:", handler)
	return utils.SuccessResponse(c, 201, "Policies Added Successfully", map[string]any{
		"rows_added": count,
	}, nil)
}

func (h *Handler) AddPolicy(c echo.Context) error{
	handler := "AddPolicy"

	type jsonBody struct {
		Title       string `json:"title" validate:"required"`
		Description string `json:"description" validate:"required"`
		Category    string `json:"category" validate:"required"`
	}

	var payload jsonBody

	ctx := c.Request().Context()

	if err := BindAndValidate(c, &payload); err != nil {
		h.Logger.WarnContext(ctx, "Request failed preprocessing", "error", err)
		return utils.ErrorResponse(c, http.StatusBadRequest, "Validation or Binding failed... Check payload parameters and try again", err.Error())
	}

	caser := cases.Title(language.English, cases.NoLower)
	err := h.DB.AddPolicy(ctx, database.AddPolicyParams{
		Title: caser.String(payload.Title),
		Description: payload.Description,
		Category: payload.Category,
	})	

	if err != nil{
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "Error:", msg, "Handler:", handler)
		return  utils.ErrorResponse(c, statusCode, msg,  http.StatusText(statusCode))
	}

	cache.PoliciesCache.DeleteAll()

	h.Logger.InfoContext(ctx, "Policy added successfully", "Handler:", handler)
	return utils.SuccessResponse(c, 201, "Policy Added Successfully",nil, nil)
}


func (h *Handler) GetAllPolicies(c echo.Context) error {
	handler := "GetAllPolicies"
	ctx := c.Request().Context()

	items := cache.PoliciesCache.Get(policiesCacheKey)
	if items != nil{
		h.Logger.InfoContext(ctx, "Policies retrieved Successfully", "Handler:", handler)
		return utils.SuccessResponse(c, 201, "Policies retrieved Successfully", items.Value(), nil)
	}
		
	policies, err := h.DB.GetPolicies(ctx)

	if err != nil{
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occured:", "Error:", msg, "Handler:", handler)
		return  utils.ErrorResponse(c, statusCode, msg,  http.StatusText(statusCode))
	}

	cache.PoliciesCache.Set(policiesCacheKey ,policies, ttlcache.DefaultTTL)
	h.Logger.InfoContext(ctx, "Policies retrieved Successfully", "Handler:", handler)
	return utils.SuccessResponse(c, http.StatusOK, "Policies retrieved Successfully", policies, nil)
}

func (h *Handler) GetPoliciesByCategory(c echo.Context) error {
	handler := "GetPoliciesByCategory"
	ctx := c.Request().Context()
	category := c.QueryParam("category")

	cacheKey := fmt.Sprintf("%s:%s", policiesCacheKey, category)

	items := cache.PoliciesCache.Get(cacheKey)
	if items != nil {
		h.Logger.InfoContext(ctx, "Policies retrieved successfully from cache", "Handler:", handler)
		return utils.SuccessResponse(c, http.StatusOK, "Policies retrieved Successfully", items.Value(), nil)
	}

	policies, err := h.DB.GetPoliciesByCategory(ctx, category)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred:", "Error:", msg, "Handler:", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cache.PoliciesCache.Set(cacheKey, policies, ttlcache.DefaultTTL)

	h.Logger.InfoContext(ctx, "Policies retrieved successfully from database", "Handler:", handler)
	return utils.SuccessResponse(c, http.StatusOK, "Policies retrieved Successfully", policies, nil)
}

func (h *Handler) GetPolicyById(c echo.Context) error{
	handler := "GetPolicyById"
	ctx := c.Request().Context()

	policy_id, err := uuid.Parse(c.Param("policy_id"))
	if err != nil{
		h.Logger.InfoContext(ctx, "Invalid policy id", "Details", map[string]any{
		"Location": handler,
		"PolicyID": policy_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for policy_id", err.Error())
	}

	policy, err := h.DB.GetPolicyByID(ctx, policy_id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred:", "Error:", msg, "Location:", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	h.Logger.InfoContext(ctx, "Policy retrieved successfully from database", "Handler:", handler, "Policy:", policy)
	return utils.SuccessResponse(c, http.StatusOK, "Policy retrieved Successfully", policy, nil)
}

func (h *Handler) UpdatePolicy(c echo.Context) error{
	handler := "UpdatePolicy"
	ctx := c.Request().Context()

	type payload struct{
		Title       string    `json:"title" validate:"required"`
		Description string    `json:"description" validate:"required"`
		Category    string    `json:"category" validate:"required"`
	}
	policy_id, err := uuid.Parse(c.Param("policy_id"))
	if err != nil{
		h.Logger.InfoContext(ctx, "Invalid policy id", "Details", map[string]any{
		"Location": handler,
		"PolicyID": policy_id,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for policy_id", err.Error())
	}
	params := &payload{}
	if err := BindAndValidate(c, params); err != nil{
		h.Logger.InfoContext(ctx, "Validation or binding failed", "Details", map[string]any{
			"Location":  handler,
			"Error(s)": err,
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid or missing policy parameter(s). Check and try again", err)
	}
	caser := cases.Title(language.English, cases.NoLower)
	err = h.DB.UpdatePolicy(ctx, database.UpdatePolicyParams{
		ID: policy_id,
		Title: caser.String(params.Title),
		Description: params.Description,
		Category: params.Category,
	})
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred:", "Error:", msg, "Location:", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cache.PoliciesCache.DeleteAll()
	h.Logger.InfoContext(ctx, "Policy updated successfully", "Location:", handler)
	return utils.SuccessResponse(c, http.StatusOK, "Operation successful", nil, nil)
}

func(h *Handler) DeletePolicy(c echo.Context) error{
	handler := "DeletePolicy"
	ctx := c.Request().Context()

	policy_id, err := uuid.Parse(c.Param("policy_id"))
	if err != nil{
		h.Logger.InfoContext(ctx, "Invalid policy id", "Details", map[string]any{
		"Location": handler,
		"PolicyID": policy_id,
		})

		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid UUID format for policy_id", err.Error())
	}

	policy, err := h.DB.DeletePolicy(ctx, policy_id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "[ERROR]: An error occurred:", "Error:", msg, "Location:", handler)
		return utils.ErrorResponse(c, statusCode, msg, http.StatusText(statusCode))
	}

	cache.PoliciesCache.DeleteAll()
	h.Logger.InfoContext(ctx, "Policy Deleted successfully", "Location:", handler, "Policy:", policy)
	return utils.SuccessResponse(c, http.StatusOK, "Operation successful", nil, nil)
}