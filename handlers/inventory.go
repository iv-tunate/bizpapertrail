package handlers

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/iv-tunate/bizpapertrail/database"
	"github.com/iv-tunate/bizpapertrail/internal/cache"
	"github.com/iv-tunate/bizpapertrail/internal/utils"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jellydator/ttlcache/v3"
	"github.com/labstack/echo"
)

var inventoryCacheKey = "Inventory"

type catalogueItem struct {
	Name  string  `json:"name" validate:"required"`
	Price float64 `json:"price" validate:"required,gt=0"`
}

func (h *Handler) AddItemToInventory(c echo.Context) error {
	handler := "AddItemToInventory"
	ctx := c.Request().Context()

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid business ID", "Details", map[string]any{
			"handler": handler,
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID", 400)
	}

	user_id, err := uuid.Parse(c.Get("user_id").(string))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid user ID", "Details", map[string]any{
			"handler": handler,
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", 400)
	}

	type requestBody struct {
		Items []catalogueItem `json:"items" validate:"required,dive"`
	}

	payload := new(requestBody)
	if err := BindAndValidate(c, payload); err != nil {
		h.Logger.ErrorContext(ctx, "Invalid json payload", "Details", map[string]any{
			"handler": handler,
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", 400)
	}

	batchItems := make([]database.AddItemsToInventoryParams, len(payload.Items))
	for i, item := range payload.Items {
		var priceNumeric pgtype.Numeric
		_ = priceNumeric.Scan(fmt.Sprintf("%.2f", item.Price))

		batchItems[i] = database.AddItemsToInventoryParams{
			BusinessID: business_id,
			UserID:     user_id,
			Name:       item.Name,
			Price:      priceNumeric,
		}
	}
	count, err := h.DB.AddItemsToInventory(ctx, batchItems)
	if err != nil {
		statusCode, message := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to add items to inventory", "Details", map[string]any{
			"handler":     handler,
			"error":       err.Error(),
			"status_code": statusCode,
			"message":     message,
		})
		return utils.ErrorResponse(c, statusCode, "An error occured", 500)
	}

	cacheKey := fmt.Sprintf("%s:%s", inventoryCacheKey, business_id)
	cache.InventoryCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Item(s) added to inventory successfully", "Details", map[string]any{
		"handler":     handler,
		"business_id": business_id,
		"user_id":     user_id,
		"count":       count,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Item(s) added to inventory successfully", "success", map[string]any{
		"count": count,
	})
}

func (h *Handler) GetInventoryItems(c echo.Context) error {
	handler := "GetInventoryItems"
	ctx := c.Request().Context()

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid business ID", "Details", map[string]any{
			"handler":     handler,
			"business_id": c.Param("business_id"),
			"error":       err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID", 400)
	}

	user_id, err := uuid.Parse(c.Get("user_id").(string))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid user ID", "Details", map[string]any{
			"handler": handler,
			"user_id": c.Get("user_id"),
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", 400)
	}

	premium, err := h.DB.CheckPremiumStatus(ctx, user_id)
	if err != nil {
		statusCode, msg := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "An error occured while checking user's premium status", "Details", map[string]any{
			"err":      err,
			"code":     statusCode,
			"message":  msg,
			"Location": handler,
			"user_id":  user_id,
		})

		return utils.ErrorResponse(c, statusCode, "An error occured", nil)
	}

	if premium == false {
		h.Logger.WarnContext(ctx, "An empty slice of catalogue items was returned to the user because they have no subscription", "Details", map[string]any{
			"Location": handler,
			"user_id":  user_id,
		})
		return utils.SuccessResponse(c, 200, "Empty Catalogue retrieved because you have no subscription", []database.Inventory{}, nil)
	}

	cacheKey := fmt.Sprintf("%s:%s", inventoryCacheKey, business_id)
	cachedItems := cache.InventoryCache.Get(cacheKey)

	if cachedItems != nil && len(cachedItems.Value()) > 0 {
		h.Logger.InfoContext(ctx, "Inventory items retrieved from cache", "Details", map[string]any{
			"handler":     handler,
			"business_id": business_id,
			"user_id":     user_id,
			"count":       len(cachedItems.Value()),
		})
		return utils.SuccessResponse(c, http.StatusOK, "Inventory items retrieved successfully", cachedItems.Value(), nil)
	}

	inventoryItems, err := h.DB.GetInventoryItems(ctx, database.GetInventoryItemsParams{
		BusinessID: business_id,
		UserID:     user_id,
	})
	if err != nil {
		statusCode, message := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to retrieve inventory items", "Details", map[string]any{
			"handler":     handler,
			"business_id": business_id,
			"user_id":     user_id,
			"error":       err.Error(),
			"status_code": statusCode,
			"message":     message,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An error occurred", 500)
	}

	cache.InventoryCache.Set(cacheKey, inventoryItems, ttlcache.DefaultTTL)
	return utils.SuccessResponse(c, http.StatusOK, "Inventory items retrieved successfully", inventoryItems, nil)
}

func (h *Handler) RemoveInventoryItem(c echo.Context) error {
	handler := "RemoveInventoryItem"
	ctx := c.Request().Context()

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid business ID", "Details", map[string]any{
			"handler":     handler,
			"business_id": c.Param("business_id"),
			"error":       err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID", 400)
	}
	user_id, err := uuid.Parse(c.Get("user_id").(string))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid user ID", "Details", map[string]any{
			"handler": handler,
			"user_id": c.Get("user_id"),
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", 400)
	}

	item_id, err := uuid.Parse(c.QueryParam("item_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid item ID", "Details", map[string]any{
			"handler": handler,
			"item_id": c.Param("item_id"),
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid item ID", 400)
	}

	err = h.DB.DeleteInventoryItem(ctx, database.DeleteInventoryItemParams{
		BusinessID: business_id,
		UserID:     user_id,
		ID:         item_id,
	})
	if err != nil {
		statusCode, message := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to remove inventory item", "Details", map[string]any{
			"handler":     handler,
			"business_id": business_id,
			"user_id":     user_id,
			"item_id":     item_id,
			"error":       err.Error(),
			"status_code": statusCode,
			"message":     message,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An error occurred", 500)
	}

	cacheKey := fmt.Sprintf("%s:%s", inventoryCacheKey, business_id)
	cache.InventoryCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Inventory item removed successfully", "Details", map[string]any{
		"handler":     handler,
		"business_id": business_id,
		"user_id":     user_id,
		"item_id":     item_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Inventory item removed successfully", "success", nil)
}

func (h *Handler) UpdateInventoryItem(c echo.Context) error {
	handler := "UpdateInventoryItem"
	ctx := c.Request().Context()

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid business ID", "Details", map[string]any{
			"handler":     handler,
			"business_id": c.Param("business_id"),
			"error":       err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID", 400)
	}
	user_id, err := uuid.Parse(c.Get("user_id").(string))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid user ID", "Details", map[string]any{
			"handler": handler,
			"user_id": c.Get("user_id"),
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", 400)
	}

	item_id, err := uuid.Parse(c.QueryParam("item_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid item ID", "Details", map[string]any{
			"handler": handler,
			"item_id": c.Param("item_id"),
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid item ID", 400)
	}

	payload := new(catalogueItem)

	if err := BindAndValidate(c, payload); err != nil {
		h.Logger.ErrorContext(ctx, "Invalid json payload", "Details", map[string]any{
			"handler": handler,
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload", 400)
	}

	var priceNumeric pgtype.Numeric
	_ = priceNumeric.Scan(fmt.Sprintf("%.2f", payload.Price))

	err = h.DB.UpdateInventoryItem(ctx, database.UpdateInventoryItemParams{
		BusinessID: business_id,
		UserID:     user_id,
		ID:         item_id,
		Name:       payload.Name,
		Price:      priceNumeric,
	})
	if err != nil {
		statusCode, message := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to update inventory item", "Details", map[string]any{
			"handler":     handler,
			"business_id": business_id,
			"user_id":     user_id,
			"item_id":     item_id,
			"error":       err.Error(),
			"status_code": statusCode,
			"message":     message,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An error occurred", 500)
	}

	cacheKey := fmt.Sprintf("%s:%s", inventoryCacheKey, business_id)
	cache.InventoryCache.Delete(cacheKey)

	h.Logger.InfoContext(ctx, "Inventory item updated successfully", "Details", map[string]any{
		"handler":     handler,
		"business_id": business_id,
		"user_id":     user_id,
		"item_id":     item_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Inventory item updated successfully", "success", nil)
}

func (h *Handler) GetInventoryItemById(c echo.Context) error {
	handler := "GetInventoryItemById"
	ctx := c.Request().Context()

	business_id, err := uuid.Parse(c.Param("business_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid business ID", "Details", map[string]any{
			"handler":     handler,
			"business_id": c.Param("business_id"),
			"error":       err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid business ID", 400)
	}

	item_id, err := uuid.Parse(c.Param("item_id"))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid item ID", "Details", map[string]any{
			"handler": handler,
			"item_id": c.Param("item_id"),
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid item ID", 400)
	}

	user_id, err := uuid.Parse(c.Get("user_id").(string))
	if err != nil {
		h.Logger.ErrorContext(ctx, "Invalid user ID", "Details", map[string]any{
			"handler": handler,
			"user_id": c.Get("user_id"),
			"error":   err.Error(),
		})
		return utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", 400)
	}

	inventoryItem, err := h.DB.GetInventoryItemById(ctx, database.GetInventoryItemByIdParams{
		BusinessID: business_id,
		UserID:     user_id,
		ID:         item_id,
	})
	if err != nil {
		statusCode, message := utils.ParseDbError(err)
		h.Logger.ErrorContext(ctx, "Failed to retrieve inventory item", "Details", map[string]any{
			"handler":     handler,
			"business_id": business_id,
			"user_id":     user_id,
			"item_id":     item_id,
			"error":       err.Error(),
			"status_code": statusCode,
			"message":     message,
		})
		return utils.ErrorResponse(c, http.StatusInternalServerError, "An error occurred", 500)
	}

	h.Logger.InfoContext(ctx, "Inventory item retrieved successfully", "Details", map[string]any{
		"handler":     handler,
		"business_id": business_id,
		"user_id":     user_id,
		"item_id":     item_id,
	})
	return utils.SuccessResponse(c, http.StatusOK, "Inventory item retrieved successfully", inventoryItem, nil)
}
